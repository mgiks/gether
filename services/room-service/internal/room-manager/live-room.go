package roommanager

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/messaging"
)

type liveRoom struct {
	videoState   *videoState
	usersState   *usersState
	logger       DebugLogger
	msgPublisher MessagePublisher
}

type videoState struct {
	videoPlayState      VideoPlayState
	videoPlayStateCh    chan VideoPlayState
	videoSecondsElapsed float64
	videoId             string
	mu                  sync.RWMutex
}

type usersState struct {
	ownerUserId string
	users       map[string]*user
	mu          sync.RWMutex
}

type user struct {
	id      string
	name    string
	isOwner bool
}

type VideoPlayState string

const (
	VideoUnstarted VideoPlayState = "unstarted"
	VideoPlaying   VideoPlayState = "playing"
	VideoPaused    VideoPlayState = "paused"
)

func (r *liveRoom) AddUser(ctx context.Context, userId, userName string) error {
	r.usersState.mu.Lock()

	user := &user{
		id:   userId,
		name: userName,
	}

	if userId == r.usersState.ownerUserId {
		user.isOwner = true
	}

	r.usersState.users[userId] = user

	r.usersState.mu.Unlock()

	r.logger.Debugw("room user added", "userId", userId, "isOwner", user.isOwner)

	if err := r.publishUsersUpdatedMessage(ctx); err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventUsersUpdated, err)
	}

	r.videoState.mu.RLock()
	defer r.videoState.mu.RUnlock()

	if r.videoState.videoId != "" {
		data, err := json.Marshal(contracts.RoomEventYtVideoUpdatedData{VideoId: r.videoState.videoId})
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		err = r.msgPublisher.PublishWithContext(
			ctx,
			messaging.RoomExchange,
			contracts.RoomEventYtVideoSet,
			messaging.Message{
				Target: messaging.MessageTarget{
					Type: "user",
					Ids:  []string{userId},
				},
				Type: contracts.RoomEventYtVideoSet,
				Data: data,
			},
		)

		if err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventYtVideoSet, err)
		}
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

	delete(r.usersState.users, user.id)

	r.logger.Debugw("room user removed", "userId", user.id, "isOwner", user.isOwner)

	r.usersState.mu.Unlock()

	if err := r.publishUsersUpdatedMessage(ctx); err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventUsersUpdated, err)
	}

	return nil
}

func (r *liveRoom) SetVideoPlayState(val VideoPlayState, msgType contracts.Contract) {
	r.videoState.mu.Lock()
	defer r.videoState.mu.Unlock()

	r.logger.Debugw("room 'videoPlayState' updated", "msgType", msgType, "old", r.videoState.videoPlayState, "new", val)
	r.videoState.videoPlayState = val
	r.videoState.videoPlayStateCh <- val
}

func (r *liveRoom) SetVideoSecondsElapsed(val float64, msgType contracts.Contract) {
	r.videoState.mu.Lock()
	defer r.videoState.mu.Unlock()

	r.logger.Debugw("room 'videoSecondsElapsed' updated", "msgType", msgType, "old", r.videoState.videoSecondsElapsed, "new", val)
	r.videoState.videoSecondsElapsed = val
}

func (r *liveRoom) SetVideoId(val string, msgType contracts.Contract) {
	r.videoState.mu.Lock()
	defer r.videoState.mu.Unlock()

	r.logger.Debugw("room 'videoId' updated", "msgType", msgType, "old", r.videoState.videoId, "new", val)
	r.videoState.videoId = val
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

	return r.msgPublisher.PublishWithContext(
		ctx,
		messaging.RoomExchange,
		msgType,
		messaging.Message{
			Target: messaging.MessageTarget{
				Type: "user",
				Ids:  userIds,
			},
			Type: msgType,
			Data: data,
		},
	)
}

func (r *liveRoom) PublishToViewers(ctx context.Context, msgType contracts.Contract, data []byte) error {
	r.usersState.mu.RLock()
	defer r.usersState.mu.RUnlock()

	viewerIds := []string{}
	for _, user := range r.usersState.users {
		if !user.isOwner {
			viewerIds = append(viewerIds, user.id)
		}
	}

	if len(viewerIds) == 0 {
		return nil
	}

	return r.msgPublisher.PublishWithContext(
		ctx,
		messaging.RoomExchange,
		msgType,
		messaging.Message{
			Target: messaging.MessageTarget{
				Type: "user",
				Ids:  viewerIds,
			},
			Type: msgType,
			Data: data,
		},
	)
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
			Id:      user.id,
			Name:    user.name,
			IsOwner: user.isOwner,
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

	return r.msgPublisher.PublishWithContext(
		ctx,
		messaging.RoomExchange,
		contracts.RoomEventUsersUpdated,
		messaging.Message{
			Target: messaging.MessageTarget{
				Type: "user",
				Ids:  userIds,
			},
			Type: contracts.RoomEventUsersUpdated,
			Data: data,
		},
	)
}
