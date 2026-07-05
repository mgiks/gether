package store

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/proto/auth"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	CreateUser(context.Context, *User) error
}

type User struct {
	Id          string   `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Password    password `json:"-"`
	CreatedAt   string   `json:"created_at"`
	IsActivated bool     `json:"is_activated"`
}

func (r User) ToProto() *auth.ReturnedUser {
	return &auth.ReturnedUser{
		Id:        r.Id,
		CreatedAt: r.CreatedAt,
	}
}

type password struct {
	text *string
	hash []byte
}

func (p *password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), 12)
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
