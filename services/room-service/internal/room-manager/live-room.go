package roommanager

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/messaging"
	userrole "github.com/mgiks/gether/shared/user-role"
	videoplaystate "github.com/mgiks/gether/shared/video-play-state"
)

type liveRoom struct {
	videoState   *videoState
	usersState   *usersState
	logger       DebugLogger
	msgPublisher messaging.MessagePublisher
}

type videoState struct {
	videoPlayState        videoplaystate.VideoPlayState
	videoSecondsElapsed   float64
	videoId               string
	videoStartedPlayingAt *time.Time
	mu                    sync.RWMutex
}

type usersState struct {
	ownerUserId string
	users       map[string]*user
	mu          sync.RWMutex
}

type user struct {
	id           string
	name         string
	role         userrole.UserRole
	rttInMs      float64
	pinged       bool
	connected    bool
	disconnected chan struct{}
}

func (u *user) RttInMs() float64 {
	return u.rttInMs
}

func (u *user) SetRttInMs(rtt float64) {
	if rtt > 0 {
		u.rttInMs = rtt
	}
}

func (u *user) Pong() {
	u.pinged = false
}

func (u *user) Disconnected() <-chan struct{} {
	return u.disconnected
}

func (r *liveRoom) AddUser(ctx context.Context, userId, userName string) error {
	r.usersState.mu.Lock()

	user := &user{
		id:           userId,
		name:         userName,
		role:         userrole.Viewer,
		rttInMs:      0,
		pinged:       false,
		connected:    true,
		disconnected: make(chan struct{}, 1),
	}

	if userId == r.usersState.ownerUserId {
		user.role = userrole.Owner
	}

	r.usersState.users[userId] = user

	r.usersState.mu.Unlock()

	r.logger.Debugw("room user added", "userId", userId, "role", user.role)

	if err := r.publishUsersUpdatedMessage(ctx); err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventUsersUpdated, err)
	}

	err := r.msgPublisher.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Type:    contracts.RoomRequestPlayerState,
		Targets: []string{r.usersState.ownerUserId},
	})

	if err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomRequestPlayerState, err)
	}

	return nil
}

func (r *liveRoom) RemoveUser(ctx context.Context, userId string) error {
	r.usersState.mu.Lock()

	user, exists := r.usersState.users[userId]
	if !exists {
		r.usersState.mu.Unlock()
		return fmt.Errorf("no user with userId '%v'", userId)
	}

	user.connected = false
	user.disconnected <- struct{}{}

	// delete(r.usersState.users, user.id)

	r.logger.Debugw("room user removed", "userId", user.id, "role", user.role)

	r.usersState.mu.Unlock()

	if err := r.publishUsersUpdatedMessage(ctx); err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventUsersUpdated, err)
	}

	return nil
}

func (r *liveRoom) PingUser(ctx context.Context, userId string) error {
	r.usersState.mu.Lock()
	defer r.usersState.mu.Unlock()

	user, exists := r.usersState.users[userId]
	if !exists {
		return fmt.Errorf("no user with userId '%v'", userId)
	}

	data, err := json.Marshal(contracts.RoomRequestPingData{Timestamp: time.Now().UTC().Format(time.RFC3339Nano)})
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}

	msgType := contracts.RoomRequestPing
	err = r.msgPublisher.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Targets: []string{userId},
		Type:    msgType,
		Data:    data,
	})

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	user.pinged = true
	return nil
}

func (r *liveRoom) IsUserPinged(userId string) (bool, error) {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	user, exists := r.usersState.users[userId]
	if !exists {
		return false, fmt.Errorf("no user with userId '%v'", userId)
	}

	return user.pinged, nil
}

func (r *liveRoom) Users() map[string]*user {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	return r.usersState.users
}

func (r *liveRoom) User(userId string) (*user, error) {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	user, exists := r.usersState.users[userId]
	if !exists {
		return nil, fmt.Errorf("no user with userId '%v'", userId)
	}

	return user, nil
}

func (r *liveRoom) Viewers() map[string]*user {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	viewers := make(map[string]*user)

	for id, user := range r.usersState.users {
		if r.IsOwner(id) {
			continue
		}
		viewers[id] = user
	}

	return viewers
}

func (r *liveRoom) Owner() *user {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	return r.usersState.users[r.usersState.ownerUserId]
}

func (r *liveRoom) VideoPlayState() videoplaystate.VideoPlayState {
	r.videoState.mu.RLock()
	defer r.videoState.mu.RUnlock()

	return r.videoState.videoPlayState
}

func (r *liveRoom) SetVideoPlayState(val videoplaystate.VideoPlayState, msgType contracts.Contract) {
	r.videoState.mu.Lock()
	defer r.videoState.mu.Unlock()

	r.logger.Debugw("room 'videoPlayState' updated", "msgType", msgType, "old", r.videoState.videoPlayState, "new", val)

	if val == videoplaystate.VideoPlaying {
		now := time.Now()
		r.videoState.videoStartedPlayingAt = &now
	} else {
		r.videoState.videoStartedPlayingAt = nil
	}

	r.videoState.videoPlayState = val
}

func (r *liveRoom) SetVideoSecondsElapsed(val float64, msgType contracts.Contract) {
	r.videoState.mu.Lock()
	defer r.videoState.mu.Unlock()

	r.logger.Debugw("room 'videoSecondsElapsed' updated", "msgType", msgType, "old", r.videoState.videoSecondsElapsed, "new", val)
	r.videoState.videoSecondsElapsed = val
}

func (r *liveRoom) VideoSecondsElapsed() float64 {
	r.videoState.mu.RLock()
	defer r.videoState.mu.RUnlock()

	s := r.videoState.videoSecondsElapsed
	if r.videoState.videoStartedPlayingAt != nil {
		s += time.Since(*r.videoState.videoStartedPlayingAt).Seconds()
	}

	return s
}

func (r *liveRoom) SetVideoId(val string, msgType contracts.Contract) {
	r.videoState.mu.Lock()
	defer r.videoState.mu.Unlock()

	r.logger.Debugw("room 'videoId' updated", "msgType", msgType, "old", r.videoState.videoId, "new", val)
	r.videoState.videoId = val
}

func (r *liveRoom) VideoId() string {
	r.videoState.mu.RLock()
	defer r.videoState.mu.RUnlock()

	return r.videoState.videoId
}

func (r *liveRoom) PublishToUsers(ctx context.Context, msgType contracts.Contract, data []byte) error {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	userIds := []string{}
	for _, user := range r.usersState.users {
		userIds = append(userIds, user.id)
	}

	if len(userIds) == 0 {
		return nil
	}

	return r.msgPublisher.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Targets: userIds,
		Type:    msgType,
		Data:    data,
	})
}

func (r *liveRoom) PublishToViewers(ctx context.Context, msgType contracts.Contract, data []byte) error {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	viewerIds := []string{}
	for _, user := range r.usersState.users {
		if user.role != userrole.Owner {
			viewerIds = append(viewerIds, user.id)
		}
	}

	if len(viewerIds) == 0 {
		return nil
	}

	return r.msgPublisher.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Targets: viewerIds,
		Type:    msgType,
		Data:    data,
	})
}

func (r *liveRoom) IsOwner(userId string) bool {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	return r.usersState.ownerUserId == userId
}

func (r *liveRoom) publishUsersUpdatedMessage(ctx context.Context) error {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	users := []contracts.User{}
	for _, user := range r.usersState.users {
		users = append(users, contracts.User{
			Id:        user.id,
			Name:      user.name,
			Role:      user.role,
			Connected: user.connected,
		})
	}

	data, err := json.Marshal(contracts.RoomEventUsersUpdatedData{Users: users})
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}

	userIds := []string{}
	for _, user := range users {
		userIds = append(userIds, user.Id)
	}

	return r.msgPublisher.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Targets: userIds,
		Type:    contracts.RoomEventUsersUpdated,
		Data:    data,
	})
}
