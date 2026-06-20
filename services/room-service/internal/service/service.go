package service

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/services/room-service/internal/store"
)

type Service interface {
	CreateRoom(context.Context, *store.Room) error
	GetRoomByID(ctx context.Context, roomID uint64) (store.Room, error)
}

type service struct {
	repo store.RoomRepository
}

func (s service) CreateRoom(ctx context.Context, room *store.Room) error {
	if err := s.repo.CreateRoom(ctx, room); err != nil {
		return fmt.Errorf("repo failed to create room: %w", err)
	}
	return nil
}

func (s service) GetRoomByID(ctx context.Context, roomID uint64) (store.Room, error) {
	room, err := s.repo.GetRoomByID(ctx, roomID)
	if err != nil {
		return store.Room{}, fmt.Errorf("failed to get room by id: %w", err)
	}
	return room, nil
}

func NewService(repo store.RoomRepository) service {
	return service{
		repo: repo,
	}
}
