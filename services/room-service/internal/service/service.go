package service

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/services/room-service/internal/store"
)

type Service interface {
	CreateRoom(context.Context, *store.Room) error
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

func NewService(repo store.RoomRepository) Service {
	return service{
		repo: repo,
	}
}
