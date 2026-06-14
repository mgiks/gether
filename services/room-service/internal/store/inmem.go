package store

import (
	"context"
	"sync"
)

type InMemStore struct {
	rooms      map[uint64]*Room
	lastRoomId uint64
	sync.Mutex
}

func (s *InMemStore) CreateRoom(ctx context.Context, room *Room) error {
	s.Lock()
	defer s.Unlock()

	defer func() { s.lastRoomId++ }()
	room.ID = s.lastRoomId

	s.rooms[s.lastRoomId] = room

	return nil
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		rooms:      make(map[uint64]*Room),
		lastRoomId: 0,
	}
}
