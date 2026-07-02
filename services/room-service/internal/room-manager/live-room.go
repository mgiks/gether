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
	owner               struct {
		id        string
		connected bool
	}
	viewer *struct {
		ids []string
		mu  sync.RWMutex
	}
	logger       DebugLogger
	msgPublisher MessagePublisher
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
		return nil
	}

	r.viewer.ids = append(r.viewer.ids, userId)

	viewerIds := r.viewer.ids

	userIds := []string{r.owner.id}
	userIds = append(userIds, viewerIds...)

	data, err := json.Marshal(userIds)
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}

	err = r.msgPublisher.PublishWithContext(
		ctx,
		messaging.RoomExchange,
		contracts.RoomEventUsersUpdated,
		messaging.Message{
			Target: messaging.MessageTarget{
				Type: "user",
				Ids:  viewerIds,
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

func (r *liveRoom) OwnerId() string {
	return r.owner.id
}

func (r *liveRoom) IsOwner(userId string) bool {
	return r.owner.id == userId
}
