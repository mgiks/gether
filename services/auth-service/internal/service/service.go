package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mgiks/gether/services/auth-service/internal/store"
)

type Service interface {
	CreateUser(ctx context.Context, username, email, password string) (*store.User, error)
	ForgeGuestToken() (string, error)
	ParseToken(token string) (*jwt.Token, error)
}

type service struct {
	repo      store.UserRepository
	jwtConfig jwtConfig
}

type jwtConfig struct {
	aud    string
	iss    string
	secret []byte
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

func (s service) ForgeGuestToken() (string, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("failed to generate uuid: %w", err)
	}

	claims := jwt.MapClaims{
		"sub": id.String(),
		"exp": time.Now().Add(time.Hour * 24).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": s.jwtConfig.iss,
		"aud": s.jwtConfig.aud,
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return t.SignedString(s.jwtConfig.secret)
}

func (s service) ParseToken(token string) (*jwt.Token, error) {
	options := []jwt.ParserOption{
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithNotBeforeRequired(),
		jwt.WithIssuer(s.jwtConfig.iss),
		jwt.WithAudience(),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	}

	t, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return s.jwtConfig.secret, nil
	}, options...)

	if err != nil {
		return nil, err
	}

	exp, err := t.Claims.GetExpirationTime()
	if err != nil {
		return nil, fmt.Errorf("failed to get expiration time: %w", err)
	}

	if exp.Before(time.Now()) {
		return nil, fmt.Errorf("expired token")
	}

	return t, nil
}

func NewService(repo store.UserRepository, secret []byte) service {
	return service{
		repo: repo,
		jwtConfig: jwtConfig{
			aud:    "gether",
			iss:    "gether",
			secret: secret,
		},
	}
}
