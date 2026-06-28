package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"

	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
)

type Service interface {
	CreateRoom(ctx context.Context, ownerId uint64, maxViewers uint32) (*store.Room, error)
	JoinRoom(ctx context.Context, roomId, userId string) error
	HandleRoomMessage(ctx context.Context, msg RoomMessage) error
}

type RoomMessage struct {
	SenderId string
	RoomId   string
	Type     contracts.Contract
	Data     json.RawMessage
}

type service struct {
	repo      store.RoomRepository
	logger    logging.Logger
	rmq       messaging.RabbitMq
	liveRooms *struct {
		rooms map[string]*liveRoom
		mu    sync.RWMutex
	}
}

type liveRoom struct {
	videoPlayState      videoPlayState
	videoSecondsElapsed float64
	videoId             string
	ownerId             string
	userIds             []string
	logger              interface {
		DebugW(msg string, keysAndVals ...any)
	}
}

type videoPlayState string

const (
	unstarted videoPlayState = "unstarted"
	playing   videoPlayState = "playing"
	paused    videoPlayState = "paused"
)

func (r *liveRoom) setVideoPlayState(val videoPlayState, msgType contracts.Contract) {
	r.logger.DebugW("room 'videoPlayState' updated", "msgType", msgType, "old", r.videoPlayState, "new", val)
	r.videoPlayState = val
}

func (r *liveRoom) setVideoSecondsElapsed(val float64, msgType contracts.Contract) {
	r.logger.DebugW("room 'videoSecondsElapsed' updated", "msgType", msgType, "old", r.videoSecondsElapsed, "new", val)
	r.videoSecondsElapsed = val
}

func (r *liveRoom) setVideoId(val string, msgType contracts.Contract) {
	r.logger.DebugW("room 'videoId' updated", "msgType", msgType, "old", r.videoId, "new", val)
	r.videoId = val
}

func (s service) CreateRoom(ctx context.Context, ownerId uint64, maxViewers uint32) (*store.Room, error) {
	room := &store.Room{
		OwnerId:    ownerId,
		MaxViewers: maxViewers,
	}

	if err := s.repo.CreateRoom(ctx, room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s service) JoinRoom(ctx context.Context, roomId, userId string) error {
	s.liveRooms.mu.Lock()
	defer s.liveRooms.mu.Unlock()

	if _, exists := s.liveRooms.rooms[roomId]; !exists {
		roomIdAsUint, err := strconv.ParseUint(roomId, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to convert room id '%v' to int: %w", roomId, err)
		}

		room, err := s.repo.GetRoomByID(ctx, roomIdAsUint)
		if err != nil {
			return fmt.Errorf("failed to get room by id '%v': %w", roomId, err)
		}

		ownerIdAsString := strconv.FormatUint(room.OwnerId, 10)

		s.liveRooms.rooms[roomId] = &liveRoom{
			videoPlayState: unstarted,
			userIds:        make([]string, 0),
			ownerId:        ownerIdAsString,
			logger:         s.logger,
		}
	}

	room := s.liveRooms.rooms[roomId]
	room.userIds = append(room.userIds, userId)

	data, err := json.Marshal(room.userIds)
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}

	err = s.rmq.PublishWithContext(
		ctx,
		messaging.RoomExchange,
		contracts.RoomEventUsersUpdated,
		messaging.Message{
			Target: messaging.MessageTarget{
				Type: "user",
				Ids:  room.userIds,
			},
			Type: contracts.RoomEventUsersUpdated,
			Data: data,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventUsersUpdated, err)
	}

	if room.videoId != "" {
		data, err := json.Marshal(contracts.RoomEventYtVideoUpdatedData{VideoId: room.videoId})
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		err = s.rmq.PublishWithContext(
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

func (s service) HandleRoomMessage(ctx context.Context, msg RoomMessage) error {
	s.liveRooms.mu.RLock()
	room, exists := s.liveRooms.rooms[msg.RoomId]
	if !exists {
		s.liveRooms.mu.RUnlock()
		return fmt.Errorf("room with id '%v' does not exist", msg.RoomId)
	}
	s.liveRooms.mu.RUnlock()

	if room.ownerId != msg.SenderId {
		return nil
	}

	s.liveRooms.mu.Lock()
	defer s.liveRooms.mu.Unlock()

	switch msg.Type {
	case contracts.RoomCmdSetYtVideo:
		var payload contracts.RoomCmdSetYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.setVideoId(payload.VideoId, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoUpdatedData{VideoId: room.videoId})
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoSet
		if err = s.publishRoomExchangeMsg(ctx, msgType, room.userIds, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdPlayYtVideo:
		var payload contracts.RoomCmdPlayYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.setVideoPlayState(playing, msg.Type)
		room.setVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEventPlayYtVideoData{SecondsElapsed: room.videoSecondsElapsed})
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoPlayed
		if err = s.publishRoomExchangeMsg(ctx, msgType, room.userIds, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdPauseYtVideo:
		var payload contracts.RoomCmdPauseYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.setVideoPlayState(paused, msg.Type)
		room.setVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEvenYtVideoPausedData{SecondsElapsed: room.videoSecondsElapsed})
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoPaused
		if err = s.publishRoomExchangeMsg(ctx, msgType, room.userIds, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdSeekYtVideo:
		var payload contracts.RoomCmdSeekYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.setVideoPlayState(paused, msg.Type)
		room.setVideoSecondsElapsed(payload.SecondToSeekTo, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoSeekedData{SecondToSeekTo: room.videoSecondsElapsed})
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoSeeked
		if err = s.publishRoomExchangeMsg(ctx, msgType, room.userIds, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}
	}

	return nil
}

func (s service) publishRoomExchangeMsg(ctx context.Context, msgType contracts.Contract, userIds []string, data json.RawMessage) error {
	return s.rmq.PublishWithContext(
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

func NewService(repo store.RoomRepository, logger logging.Logger, rmq messaging.RabbitMq) service {
	return service{
		repo:   repo,
		logger: logger,
		rmq:    rmq,
		liveRooms: &struct {
			rooms map[string]*liveRoom
			mu    sync.RWMutex
		}{
			rooms: make(map[string]*liveRoom),
		}}
}
