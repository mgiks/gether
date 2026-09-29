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
	users              *users
	emailConfirmations *emailConfirmations
	refreshTokens      *refreshTokens
}

func (s *InMemStore) Users() UserRepository {
	return s.users
}

func (s *InMemStore) EmailConfirmations() EmailConfirmationRepository {
	return s.emailConfirmations
}

func (s *InMemStore) RefreshTokens() RefreshTokenRepository {
	return s.refreshTokens
}

type users struct {
	byId map[string]*User
	mu   sync.RWMutex
}

type emailConfirmations struct {
	byId map[string]*EmailConfirmation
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

func (u *users) Update(ctx context.Context, user *User) error {
	u.mu.Lock()
	defer u.mu.Unlock()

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

func (e *emailConfirmations) Create(ctx context.Context, eConf *EmailConfirmation) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	uuid, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("failed to generate uuid: %w", err)
	}

	eConf.Id = uuid.String()
	eConf.ExpiresAt = time.Now().Add(time.Minute * 10).Format(time.RFC3339)
	eConf.CreatedAt = time.Now().Format(time.RFC3339)

	e.byId[eConf.Id] = eConf

	return nil
}

func (e *emailConfirmations) DeleteByUserId(ctx context.Context, userId string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, eConf := range e.byId {
		if eConf.UserId == userId {
			delete(e.byId, eConf.Id)
			return nil
		}
	}

	return fmt.Errorf("resourse not found")
}

func (e *emailConfirmations) GetByUserId(ctx context.Context, userId string) (EmailConfirmation, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, eConf := range e.byId {
		if eConf.UserId == userId {
			return *eConf, nil
		}
	}

	return EmailConfirmation{}, fmt.Errorf("email confirmation not found")
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		users: &users{
			byId: make(map[string]*User),
		},
		emailConfirmations: &emailConfirmations{
			byId: make(map[string]*EmailConfirmation),
		},
		refreshTokens: &refreshTokens{
			byValue: map[string]*RefreshToken{},
		},
	}
}
