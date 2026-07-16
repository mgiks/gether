package service

import (
	"context"
	"encoding/json"
	"fmt"

	roommanager "github.com/mgiks/gether/services/room-service/internal/room-manager"
	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
	"github.com/mgiks/gether/shared/types"
)

type Service interface {
	CreateRoom(ctx context.Context, ownerId string, maxViewers int) (*store.Room, error)
	GetRoomById(ctx context.Context, id string) (*store.Room, error)
	JoinRoom(ctx context.Context, roomId, userId, userName string) error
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
	msgBroker messaging.MessageBroker
	roomMngr  roommanager.RoomManager
}

func (s service) CreateRoom(ctx context.Context, ownerId string, maxViewers int) (*store.Room, error) {
	room := &store.Room{
		OwnerId:    ownerId,
		MaxViewers: maxViewers,
	}

	if err := s.repo.CreateRoom(ctx, room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s service) GetRoomById(ctx context.Context, id string) (*store.Room, error) {
	room, err := s.repo.GetRoomByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &room, nil
}

func (s service) JoinRoom(ctx context.Context, roomId, userId, userName string) error {
	room, exists := s.roomMngr.GetLiveRoom(roomId)

	if !exists {
		r, err := s.repo.GetRoomByID(ctx, roomId)
		if err != nil {
			return fmt.Errorf("failed to get room by id '%v': %w", roomId, err)
		}

		room = s.roomMngr.NewLiveRoom(roomId, r.OwnerId, r.MaxViewers, s.logger, s.msgBroker)
	}

	if err := room.AddUser(ctx, userId, userName); err != nil {
		return fmt.Errorf("failed to add user to room: %w", err)
	}

	return nil
}

func (s service) HandleRoomMessage(ctx context.Context, msg RoomMessage) error {
	room, exists := s.roomMngr.GetLiveRoom(msg.RoomId)
	if !exists {
		return fmt.Errorf("room with id '%v' does not exist", msg.RoomId)
	}

	if !isMessageAllowed(msg.Type, msg.SenderId, room) {
		return nil
	}

	switch msg.Type {
	case contracts.RoomCmdSetYtVideo:
		var payload contracts.RoomCmdSetYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoId(payload.VideoId, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoSetData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoSet
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdPlayYtVideo:
		var payload contracts.RoomCmdPlayYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoPlayState(types.VideoPlaying, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoPlayedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoPlayed
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdPauseYtVideo:
		var payload contracts.RoomCmdPauseYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoPlayState(types.VideoPaused, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEvenYtVideoPausedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoPaused
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdEndYtVideo:
		var payload contracts.RoomCmdEndYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoPlayState(types.VideoEnded, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoEndedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoEnded
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdSeekYtVideo:
		var payload contracts.RoomCmdSeekYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoSecondsElapsed(payload.SecondToSeekTo, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoSeekedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoSeeked
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomEventUserDisconnected:
		var payload contracts.RoomEventUserDisconnectedData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		if err := room.RemoveUser(ctx, payload.UserId); err != nil {
			return fmt.Errorf("failed to remove user: '%v'", err)
		}

	case contracts.RoomInfoPlayerState:
		var payload contracts.RoomInfoPlayerStateData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoId(payload.YtVideoId, msg.Type)
		room.SetVideoPlayState(payload.PlayState, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		msgType := contracts.RoomInfoPlayerState
		if err := room.PublishToViewers(ctx, msgType, msg.Data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}
	}

	return nil
}

type isOwnerer interface {
	IsOwner(userId string) bool
}

func isMessageAllowed(msgType contracts.Contract, senderId string, room isOwnerer) bool {
	switch msgType {
	case contracts.RoomCmdSetYtVideo,
		contracts.RoomCmdPlayYtVideo,
		contracts.RoomCmdPauseYtVideo,
		contracts.RoomCmdEndYtVideo,
		contracts.RoomCmdSeekYtVideo,
		contracts.RoomInfoPlayerState:
		return room.IsOwner(senderId)
	case contracts.RoomEventUserDisconnected:
		return true
	}
	return false
}

func NewService(repo store.RoomRepository, roomMngr roommanager.RoomManager, logger logging.Logger, msgBroker messaging.MessageBroker) service {
	return service{
		repo:      repo,
		logger:    logger,
		msgBroker: msgBroker,
		roomMngr:  roomMngr,
	}
}
