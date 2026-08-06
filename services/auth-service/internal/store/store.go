package store

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/proto/auth"
	"golang.org/x/crypto/bcrypt"
)

type Store interface {
	Users() UserRepository
	RefreshTokens() RefreshTokenRepository
}

type UserRepository interface {
	Create(context.Context, *User) error
	GetByEmail(ctx context.Context, email string) (User, error)
	GetById(ctx context.Context, id string) (User, error)
}

type RefreshTokenRepository interface {
	Create(context.Context, *RefreshToken) error
	GetByValue(ctx context.Context, value string) (RefreshToken, error)
	DeleteByValue(ctx context.Context, value string)
}

type RefreshToken struct {
	UserId    string `json:"user_id"`
	Value     string `json:"value"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}

type User struct {
	Id          string   `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Password    password `json:"-"`
	CreatedAt   string   `json:"created_at"`
	IsActivated bool     `json:"is_activated"`
}

func (r User) ToProto() *auth.User {
	return &auth.User{
		Id:        r.Id,
		UserName:  r.Username,
		CreatedAt: r.CreatedAt,
	}
}

type password struct {
	text *string
	hash []byte
}

func (p *password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	p.text = &text
	p.hash = hash

	return nil
}

func (p *password) CheckPassword(password string) error {
	if err := bcrypt.CompareHashAndPassword(p.hash, []byte(password)); err != nil {
		return err
	}

	return nil
}
