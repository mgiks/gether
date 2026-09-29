package store

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/proto/auth"
	"golang.org/x/crypto/bcrypt"
)

type Store interface {
	Users() UserRepository
	EmailConfirmations() EmailConfirmationRepository
	RefreshTokens() RefreshTokenRepository
}

type UserRepository interface {
	Create(context.Context, *User) error
	Update(context.Context, *User) error
	GetByEmail(ctx context.Context, email string) (User, error)
	GetById(ctx context.Context, id string) (User, error)
}

type EmailConfirmationRepository interface {
	Create(context.Context, *EmailConfirmation) error
	DeleteByUserId(ctx context.Context, userId string) error
	GetByUserId(ctx context.Context, userId string) (EmailConfirmation, error)
}

type RefreshTokenRepository interface {
	Create(context.Context, *RefreshToken) error
	GetByValue(ctx context.Context, value string) (RefreshToken, error)
	DeleteByValue(ctx context.Context, value string)
}

type RefreshToken struct {
	UserId    string `json:"user_id"`
	Value     string `json:"value"`
	ExpiresAt string `json:"expires_at"`
	CreatedAt string `json:"created_at"`
}

type EmailConfirmation struct {
	Id        string   `json:"id"`
	UserId    string   `json:"user_id"`
	CodeHash  hashable `json:"-"`
	ExpiresAt string   `json:"expires_at"`
	CreatedAt string   `json:"created_at"`
}

type User struct {
	Id               string   `json:"id"`
	Username         string   `json:"username"`
	Email            string   `json:"email"`
	Password         hashable `json:"-"`
	IsEmailConfirmed bool     `json:"is_email_confirmed"`
	CreatedAt        string   `json:"created_at"`
}

func (r User) ToProto() *auth.User {
	return &auth.User{
		Id:        r.Id,
		UserName:  r.Username,
		CreatedAt: r.CreatedAt,
	}
}

type hashable struct {
	text *string
	hash []byte
}

func (p *hashable) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash: %w", err)
	}

	p.text = &text
	p.hash = hash

	return nil
}

func (p *hashable) Check(text string) error {
	if err := bcrypt.CompareHashAndPassword(p.hash, []byte(text)); err != nil {
		return err
	}

	return nil
}
