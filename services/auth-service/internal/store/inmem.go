package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

type InMemStore struct {
	users map[string]*User
	sync.Mutex
}

func (s *InMemStore) CreateUser(ctx context.Context, user *User) error {
	s.Lock()
	defer s.Unlock()

	uuid, err := uuid.NewRandom()
	if err != nil {
		return fmt.Errorf("failed to generate uuid: %w", err)
	}

	user.Id = uuid.String()

	s.users[user.Id] = user

	return nil
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		users: make(map[string]*User),
	}
}
