package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mgiks/gether/services/auth-service/internal/store"
	"github.com/mgiks/gether/shared/errs"
	authPb "github.com/mgiks/gether/shared/proto/auth"
)

var ErrInvalidCredentials = fmt.Errorf("invalid credentials")

const userAccessTokenExpiresIn = time.Minute * 4

type Service interface {
	CreateUser(ctx context.Context, username, email, password string) (u *store.User, code string, err error)
	ConfirmUserEmail(ctx context.Context, userId, code string) error

	ForgeGuestAccessToken() (AccessToken, store.User, error)
	ForgeUserTokenPair(ctx context.Context, email, password string) (AccessToken, RefreshToken, store.User, error)

	RefreshUserAccessToken(ctx context.Context, refreshToken string) (AccessToken, store.User, error)
	ValidateAccessToken(token string) (tokenSubject string, err error)
}

type AccessToken struct {
	Value            string
	ExpiresInSeconds float64
}

func (t AccessToken) ToProto() *authPb.AccessToken {
	return &authPb.AccessToken{
		Value:            t.Value,
		ExpiresInSeconds: t.ExpiresInSeconds,
	}
}

type RefreshToken struct {
	Value     string
	ExpiresAt string
}

func (t RefreshToken) ToProto() *authPb.RefreshToken {
	return &authPb.RefreshToken{
		Value:     t.Value,
		ExpiresAt: t.ExpiresAt,
	}
}

type service struct {
	store     store.Store
	jwtConfig jwtConfig
}

type jwtConfig struct {
	aud    string
	iss    string
	secret []byte
}

func (s service) CreateUser(ctx context.Context, username, email, password string) (*store.User, string, error) {
	user := &store.User{
		Username: username,
		Email:    email,
	}

	if err := user.Password.Set(password); err != nil {
		return nil, "", fmt.Errorf("failed to set password: %w", err)
	}

	c, err := rand.Int(rand.Reader, big.NewInt(999999))
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate registration code: %w", err)
	}

	if err := s.store.Users().Create(ctx, user); err != nil {
		return nil, "", fmt.Errorf("failed to create user: %w", err)
	}

	code := fmt.Sprintf("%06s", c.String())

	eConf := &store.EmailConfirmation{
		UserId: user.Id,
	}

	if err := eConf.CodeHash.Set(code); err != nil {
		return nil, "", fmt.Errorf("failed to hash code: %w", err)
	}

	if err := s.store.EmailConfirmations().Create(ctx, eConf); err != nil {
		return nil, "", fmt.Errorf("failed to create email confirmation: %w", err)
	}

	return user, code, nil
}

// TODO: make it atomic
func (s service) ConfirmUserEmail(ctx context.Context, userId, code string) error {
	u, err := s.store.Users().GetById(ctx, userId)
	if err != nil {
		return fmt.Errorf("unable to find user with such id: %w", err)
	}

	eConf, err := s.store.EmailConfirmations().GetByUserId(ctx, userId)
	if err != nil {
		return fmt.Errorf("failed to find email confirmation: %w", err)
	}

	if err := eConf.CodeHash.Check(code); err != nil {
		return fmt.Errorf("invalid code: %w", err)
	}

	u.IsEmailConfirmed = true

	if err := s.store.Users().Update(ctx, &u); err != nil {
		return fmt.Errorf("failed to update user's data: %w", err)
	}

	if err := s.store.EmailConfirmations().DeleteByUserId(ctx, eConf.UserId); err != nil {
		return fmt.Errorf("failed to delete email confirmation: %w", err)
	}

	return nil
}

func (s service) ForgeGuestAccessToken() (AccessToken, store.User, error) {
	userId, err := uuid.NewRandom()
	if err != nil {
		return AccessToken{}, store.User{}, fmt.Errorf("failed to generate uuid: %w", err)
	}

	expiresIn := time.Hour * 24

	token, err := s.forgeAccessToken(userId.String(), expiresIn)
	if err != nil {
		return AccessToken{}, store.User{}, err
	}

	return AccessToken{Value: token, ExpiresInSeconds: expiresIn.Seconds()}, store.User{Id: userId.String()}, nil
}

func (s service) ForgeUserTokenPair(ctx context.Context, email, password string) (AccessToken, RefreshToken, store.User, error) {
	user, err := s.store.Users().GetByEmail(ctx, email)
	if err != nil {
		return AccessToken{}, RefreshToken{}, store.User{}, fmt.Errorf("failed to get user by email: %w", err)
	}

	if err := user.Password.Check(password); err != nil {
		return AccessToken{}, RefreshToken{}, store.User{}, ErrInvalidCredentials
	}

	expiresIn := userAccessTokenExpiresIn

	accessToken, err := s.forgeAccessToken(user.Id, expiresIn)
	if err != nil {
		return AccessToken{}, RefreshToken{}, store.User{}, fmt.Errorf("failed to create access token: %w", err)
	}

	expiresAt := time.Now().Add(time.Hour * 24 * 30).UTC().Format(time.RFC3339)

	refreshToken, err := s.forgeRefreshToken(ctx, user.Id, expiresAt)
	if err != nil {
		return AccessToken{}, RefreshToken{}, store.User{}, fmt.Errorf("failed to create refresh token: %w", err)
	}

	return AccessToken{Value: accessToken, ExpiresInSeconds: expiresIn.Seconds()},
		RefreshToken{Value: refreshToken, ExpiresAt: expiresAt},
		store.User{Id: user.Id, Username: user.Username},
		nil
}

func (s service) RefreshUserAccessToken(ctx context.Context, refreshToken string) (AccessToken, store.User, error) {
	rToken, err := s.store.RefreshTokens().GetByValue(ctx, refreshToken)
	if err != nil {
		return AccessToken{}, store.User{}, errs.ErrInvalidToken
	}

	t, err := time.Parse(time.RFC3339, rToken.ExpiresAt)
	if err != nil {
		return AccessToken{}, store.User{}, fmt.Errorf("failed to parse token expiration time: %w", err)
	}

	if t.Before(time.Now()) {
		s.store.RefreshTokens().DeleteByValue(ctx, rToken.Value)
		return AccessToken{}, store.User{}, errs.ErrExpiredToken
	}

	expiresIn := userAccessTokenExpiresIn

	aToken, err := s.forgeAccessToken(rToken.UserId, expiresIn)
	if err != nil {
		return AccessToken{}, store.User{}, fmt.Errorf("failed to forge access token")
	}

	user, err := s.store.Users().GetById(ctx, rToken.UserId)
	if err != nil {
		return AccessToken{}, store.User{}, fmt.Errorf("failed to find user by token's user id")
	}

	return AccessToken{Value: aToken, ExpiresInSeconds: expiresIn.Seconds()}, store.User{Id: user.Id, Username: user.Username}, nil
}

func (s service) ValidateAccessToken(token string) (tokenSubject string, err error) {
	t, err := s.parseAccessToken(token)
	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return "", errs.ErrExpiredToken
		default:
			return "", errs.ErrInvalidToken
		}
	}

	sub, err := t.Claims.GetSubject()
	if err != nil {
		return "", fmt.Errorf("failed to get subject from token: %w", err)
	}

	return sub, nil
}

func NewService(store store.Store, secret []byte) service {
	return service{
		store: store,
		jwtConfig: jwtConfig{
			iss:    "gether",
			aud:    "gether",
			secret: secret,
		},
	}
}

func (s service) forgeAccessToken(userId string, expiresIn time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": userId,
		"exp": time.Now().Add(expiresIn).UTC().Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": s.jwtConfig.iss,
		"aud": s.jwtConfig.aud,
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessToken, err := t.SignedString(s.jwtConfig.secret)
	if err != nil {
		return "", fmt.Errorf("failed to create access token: %w", err)
	}

	return accessToken, nil
}

func (s service) forgeRefreshToken(ctx context.Context, userId, expiresAt string) (string, error) {
	token := &store.RefreshToken{
		UserId:    userId,
		ExpiresAt: expiresAt,
	}

	if err := s.store.RefreshTokens().Create(ctx, token); err != nil {
		return "", err
	}

	return token.Value, nil
}

func (s service) parseAccessToken(token string) (*jwt.Token, error) {
	t, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return s.jwtConfig.secret, nil
	}, s.jwtParserOptions()...)

	if err != nil {
		return nil, err
	}

	return t, nil
}

func (s service) jwtParserOptions() []jwt.ParserOption {
	return []jwt.ParserOption{
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithNotBeforeRequired(),
		jwt.WithIssuer(s.jwtConfig.iss),
		jwt.WithAudience(),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	}

}
