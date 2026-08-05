package store

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type InMemStore struct {
	room        *room
	chatMessage *chatMessage
}

func (s *InMemStore) Room() RoomRepository {
	return s.room
}

func (s *InMemStore) ChatMessage() ChatMessageRepository {
	return s.chatMessage
}

type room struct {
	byId map[string]*Room
	mu   sync.Mutex
}

func (r *room) Create(ctx context.Context, room *Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("failed to generate uuid: %w", err)
	}

	room.Id = id.String()
	room.CreatedAt = time.Now().Format(time.RFC3339)

	r.byId[room.Id] = room

	return nil
}

func (r *room) GetByID(ctx context.Context, id string) (Room, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	room, exists := r.byId[id]
	if !exists {
		return Room{}, fmt.Errorf("no such room with id '%v'", id)
	}

	return *room, nil
}

type chatMessage struct {
	byRoomId map[string][]*ChatMessage
	count    int64
	mu       sync.RWMutex
}

func (m *chatMessage) Create(ctx context.Context, message *ChatMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	message.Id = m.count
	m.count++

	message.CreatedAt = time.Now().Format(time.RFC3339)

	m.byRoomId[message.RoomId] = append(m.byRoomId[message.RoomId], message)
	return nil
}

func (m *chatMessage) GetByRoomId(ctx context.Context, roomId string) ([]*ChatMessage, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	msgs, exist := m.byRoomId[roomId]
	if !exist {
		return nil, fmt.Errorf("no messages found")
	}

	return msgs, nil
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		room: &room{
			byId: make(map[string]*Room),
		},
		chatMessage: &chatMessage{
			count:    1,
			byRoomId: make(map[string][]*ChatMessage),
		},
	}
}
