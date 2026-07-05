package service

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/services/auth-service/internal/store"
)

type Service interface {
	CreateUser(ctx context.Context, username, email, password string) (*store.User, error)
}

type service struct {
	repo store.UserRepository
}

func (s service) CreateUser(ctx context.Context, username, email, password string) (*store.User, error) {
	user := &store.User{
		Username: username,
		Email:    email,
	}

	if err := user.Password.Set(password); err != nil {
		return nil, fmt.Errorf("failed to set password: %w", err)
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func NewService(repo store.UserRepository) service {
	return service{
		repo: repo,
	}
}
