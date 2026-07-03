package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	roommanager "github.com/mgiks/gether/services/room-service/internal/room-manager"
	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
)

type Service interface {
	CreateRoom(ctx context.Context, ownerId uint64, maxViewers int) (*store.Room, error)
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
	repo     store.RoomRepository
	logger   logging.Logger
	rmq      messaging.RabbitMq
	roomMngr roommanager.RoomManager
}

func (s service) CreateRoom(ctx context.Context, ownerId uint64, maxViewers int) (*store.Room, error) {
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
	room, exists := s.roomMngr.GetLiveRoom(roomId)

	if !exists {
		roomIdAsUint, err := strconv.ParseUint(roomId, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to convert room id '%v' to int: %w", roomId, err)
		}

		r, err := s.repo.GetRoomByID(ctx, roomIdAsUint)
		if err != nil {
			return fmt.Errorf("failed to get room by id '%v': %w", roomId, err)
		}

		ownerIdAsString := strconv.FormatUint(r.OwnerId, 10)
		room = s.roomMngr.NewLiveRoom(roomId, ownerIdAsString, int(r.MaxViewers), s.logger, s.rmq)
	}

	if err := room.AddUser(ctx, userId); err != nil {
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

		data, err := json.Marshal(contracts.RoomEventYtVideoUpdatedData(payload))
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

		room.SetVideoPlayState(roommanager.VideoPlaying, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEventPlayYtVideoData(payload))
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

		room.SetVideoPlayState(roommanager.VideoPaused, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEvenYtVideoPausedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoPaused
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

		if err := room.RemoveUser(payload.UserId); err != nil {
			return fmt.Errorf("failed to remove user: %w", err)
		}

		msg := contracts.RoomEventUsersUpdatedData{
			ViewerIds: room.ViewerIds(),
		}

		owner := room.Owner()
		if owner.Connected {
			msg.OwnerId = owner.Id
		}

		data, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("failed to marshal json: %w", err)
		}

		msgType := contracts.RoomEventUsersUpdated
		if err := room.PublishToUsers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", contracts.RoomEventUsersUpdated, err)
		}

	case contracts.RoomStateYtVideoProgress:
		var payload contracts.RoomStateYtVideoProgressData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoProgressUpdatedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoProgressUpdated
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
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
		contracts.RoomCmdSeekYtVideo,
		contracts.RoomStateYtVideoProgress:
		return room.IsOwner(senderId)
	case contracts.RoomEventUserDisconnected:
		return true
	}
	return false
}

func NewService(repo store.RoomRepository, roomMngr roommanager.RoomManager, logger logging.Logger, rmq messaging.RabbitMq) service {
	return service{
		repo:     repo,
		logger:   logger,
		rmq:      rmq,
		roomMngr: roomMngr,
	}
}
