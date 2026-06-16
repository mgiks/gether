package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/mgiks/gether/shared/models"
)

type InMemStore struct {
	rooms      map[uint64]*models.Room
	lastRoomID uint64
	sync.Mutex
}

func (s *InMemStore) CreateRoom(ctx context.Context, room *models.Room) error {
	s.Lock()
	defer s.Unlock()

	defer func() { s.lastRoomID++ }()
	room.ID = s.lastRoomID

	s.rooms[s.lastRoomID] = room

	return nil
}

func (s *InMemStore) GetRoomByID(ctx context.Context, id uint64) (models.Room, error) {
	s.Lock()
	defer s.Unlock()

	room, exists := s.rooms[id]
	if !exists {
		return models.Room{}, fmt.Errorf("no such room with id '%d'", id)
	}

	return *room, nil
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		rooms:      make(map[uint64]*models.Room),
		lastRoomID: 0,
	}
}
