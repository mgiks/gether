package store

import (
	"context"
	"fmt"
	"sync"
)

type InMemStore struct {
	rooms         map[uint64]*Room
	currentRoomId uint64
	sync.Mutex
}

func (s *InMemStore) CreateRoom(ctx context.Context, room *Room) error {
	s.Lock()
	defer func() {
		s.Unlock()
		s.currentRoomId++
	}()

	room.Id = s.currentRoomId

	s.rooms[room.Id] = room

	return nil
}

func (s *InMemStore) GetRoomByID(ctx context.Context, id uint64) (Room, error) {
	s.Lock()
	defer s.Unlock()

	room, exists := s.rooms[id]
	if !exists {
		return Room{}, fmt.Errorf("no such room with id '%d'", id)
	}

	return *room, nil
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		rooms:         make(map[uint64]*Room),
		currentRoomId: 1,
	}
}
