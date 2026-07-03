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
	videoPlayState      VideoPlayState
	videoPlayStateCh    chan VideoPlayState
	videoSecondsElapsed float64
	videoId             string
	owner               owner
	viewer              *viewer
	logger              DebugLogger
	msgPublisher        MessagePublisher
}

type owner struct {
	id        string
	connected bool
}

type viewer struct {
	ids []string
	mu  sync.RWMutex
}

type VideoPlayState string

const (
	VideoUnstarted VideoPlayState = "unstarted"
	VideoPlaying   VideoPlayState = "playing"
	VideoPaused    VideoPlayState = "paused"
)

func (r *liveRoom) AddUser(ctx context.Context, userId string) error {
	r.viewer.mu.Lock()
	defer r.viewer.mu.Unlock()

	r.logger.Debugw("room user added", "userId", userId)

	if userId == r.owner.id {
		r.owner.connected = true
	} else {
		r.viewer.ids = append(r.viewer.ids, userId)
	}

	data, err := json.Marshal(contracts.RoomEventUsersUpdatedData{
		OwnerId:   r.owner.id,
		ViewerIds: r.viewer.ids,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}

	userIds := []string{r.owner.id}
	userIds = append(userIds, r.viewer.ids...)

	err = r.msgPublisher.PublishWithContext(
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

	if err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventUsersUpdated, err)
	}

	if r.videoId != "" {
		data, err := json.Marshal(contracts.RoomEventYtVideoUpdatedData{VideoId: r.videoId})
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

func (r *liveRoom) RemoveUser(userId string) error {
	if userId == r.owner.id {
		r.owner.connected = false
		return nil
	}

	r.viewer.mu.Lock()
	defer r.viewer.mu.Unlock()

	for i, id := range r.viewer.ids {
		if id == userId {
			newViewerIds := append([]string{}, r.viewer.ids[:i]...)

			if (i + 1) < len(r.viewer.ids) {
				newViewerIds = append(newViewerIds, r.viewer.ids[i+1:]...)
			}

			r.viewer.ids = newViewerIds

			return nil
		}
	}

	return fmt.Errorf("no user with userId '%v'", userId)
}

func (r *liveRoom) SetVideoPlayState(val VideoPlayState, msgType contracts.Contract) {
	r.logger.Debugw("room 'videoPlayState' updated", "msgType", msgType, "old", r.videoPlayState, "new", val)
	r.videoPlayState = val
	r.videoPlayStateCh <- val
}

func (r *liveRoom) SetVideoSecondsElapsed(val float64, msgType contracts.Contract) {
	r.logger.Debugw("room 'videoSecondsElapsed' updated", "msgType", msgType, "old", r.videoSecondsElapsed, "new", val)
	r.videoSecondsElapsed = val
}

func (r *liveRoom) SetVideoId(val string, msgType contracts.Contract) {
	r.logger.Debugw("room 'videoId' updated", "msgType", msgType, "old", r.videoId, "new", val)
	r.videoId = val
}

func (r *liveRoom) PublishToUsers(ctx context.Context, msgType contracts.Contract, data []byte) error {
	userIds := []string{}

	if r.owner.connected {
		userIds = append(userIds, r.owner.id)
	}

	r.viewer.mu.RLock()
	userIds = append(userIds, r.viewer.ids...)
	defer r.viewer.mu.RUnlock()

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
	r.viewer.mu.RLock()
	viewerIds := r.viewer.ids
	defer r.viewer.mu.RUnlock()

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
	return r.owner.id == userId
}

func (r *liveRoom) Owner() struct {
	Id        string
	Connected bool
} {
	return struct {
		Id        string
		Connected bool
	}{
		Id:        r.owner.id,
		Connected: r.owner.connected,
	}
}

func (r *liveRoom) ViewerIds() []string {
	return r.viewer.ids
}
