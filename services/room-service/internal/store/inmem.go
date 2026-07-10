package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

type InMemStore struct {
	rooms map[string]*Room
	mu    sync.Mutex
}

func (s *InMemStore) CreateRoom(ctx context.Context, room *Room) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("failed to generate uuid: %w", err)
	}

	room.Id = id.String()

	s.rooms[room.Id] = room

	return nil
}

func (s *InMemStore) GetRoomByID(ctx context.Context, id string) (Room, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	room, exists := s.rooms[id]
	if !exists {
		return Room{}, fmt.Errorf("no such room with id '%v'", id)
	}

	return *room, nil
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		rooms: make(map[string]*Room),
	}
}
