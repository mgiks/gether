package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mgiks/gether/services/auth-service/internal/store"
	"github.com/mgiks/gether/shared/env"
)

type Service interface {
	CreateUser(ctx context.Context, username, email, password string) (*store.User, error)
	ForgeGuestToken(ctx context.Context) (string, error)
}

type service struct {
	repo    store.UserRepository
	appName string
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

func (s service) ForgeGuestToken(ctx context.Context) (string, error) {
	key := env.GetString("JWT_TOKEN_SECRET", "secret")
	environment := env.GetString("ENVIRONMENT", "development")

	if environment != "development" && key == "secret" {
		return "", fmt.Errorf("unset 'JWT_TOKEN_SECRET' environment variable")
	}

	id, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("failed to generate uuid: %w", err)
	}

	claims := jwt.MapClaims{
		"sub": id.String(),
		"exp": time.Now().Add(time.Hour * 24).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": s.appName,
		"aud": s.appName,
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return t.SignedString([]byte(key))
}

func NewService(repo store.UserRepository) service {
	return service{
		repo:    repo,
		appName: "gether",
	}
}
