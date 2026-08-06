package store

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type InMemStore struct {
	users         *users
	refreshTokens *refreshTokens
}

func (s *InMemStore) Users() UserRepository {
	return s.users
}

func (s *InMemStore) RefreshTokens() RefreshTokenRepository {
	return s.refreshTokens
}

type users struct {
	byId map[string]*User
	mu   sync.RWMutex
}

type refreshTokens struct {
	byValue map[string]*RefreshToken
	mu      sync.RWMutex
}

func (t *refreshTokens) Create(ctx context.Context, token *RefreshToken) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	byteValue := make([]byte, 64)

	if _, err := rand.Read(byteValue); err != nil {
		return fmt.Errorf("failed to generate token value: %w", err)
	}

	value := base64.RawURLEncoding.EncodeToString(byteValue)

	token.Value = value
	token.CreatedAt = time.Now().String()

	t.byValue[token.Value] = token

	return nil
}

func (t *refreshTokens) GetByValue(ctx context.Context, value string) (RefreshToken, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	token, exists := t.byValue[value]
	if !exists {
		return RefreshToken{}, fmt.Errorf("token not found")
	}

	return *token, nil
}

func (t *refreshTokens) DeleteByValue(ctx context.Context, value string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.byValue, value)
}

func (u *users) Create(ctx context.Context, user *User) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	uuid, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("failed to generate uuid: %w", err)
	}

	user.Id = uuid.String()
	user.CreatedAt = time.Now().Format(time.RFC3339)

	u.byId[user.Id] = user

	return nil
}

func (u *users) GetByEmail(ctx context.Context, email string) (User, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	for _, user := range u.byId {
		if user.Email == email {
			return *user, nil
		}
	}

	return User{}, fmt.Errorf("user not found")
}

func (u *users) GetById(ctx context.Context, id string) (User, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	user, exists := u.byId[id]
	if !exists {
		return User{}, fmt.Errorf("user not found")
	}

	return *user, nil
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		users: &users{
			byId: make(map[string]*User),
		},
		refreshTokens: &refreshTokens{
			byValue: map[string]*RefreshToken{},
		},
	}
}
