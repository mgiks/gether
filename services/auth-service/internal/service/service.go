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
	ForgeUserToken(ctx context.Context, email, password string) (accessToken, refreshToken, refreshTokenExpiration string, err error)

	RefreshAccessToken(ctx context.Context, refreshToken string) (accessToken string, isValidToken bool, err error)
	ParseAccessToken(token string) (*jwt.Token, error)
	IsValidAccessToken(token *jwt.Token) (valid bool, reason string, err error)

	ForgeRoomAccessToken(roomId, userId string) (string, error)
	ParseRoomAccessToken(token string) (*jwt.Token, error)
	IsValidRoomAccessToken(token *jwt.Token, roomId string) (valid bool, reason string, err error)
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

func (s service) CreateUser(ctx context.Context, username, email, password string) (*store.User, error) {
	user := &store.User{
		Username: username,
		Email:    email,
	}

	if err := user.Password.Set(password); err != nil {
		return nil, fmt.Errorf("failed to set password: %w", err)
	}

	if err := s.store.Users().Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

type roomAccessTokenClaims struct {
	RoomId string `json:"room_id"`
	jwt.RegisteredClaims
}

func (s service) ForgeRoomAccessToken(roomId, userId string) (string, error) {
	claims := roomAccessTokenClaims{
		roomId,
		jwt.RegisteredClaims{
			Subject:   userId,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Second * 30)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    s.jwtConfig.iss,
			Audience:  jwt.ClaimStrings([]string{s.jwtConfig.aud}),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return t.SignedString(s.jwtConfig.secret)
}

func (s service) ParseRoomAccessToken(token string) (*jwt.Token, error) {
	options := []jwt.ParserOption{
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithNotBeforeRequired(),
		jwt.WithIssuer(s.jwtConfig.iss),
		jwt.WithAudience(),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	}

	t, err := jwt.ParseWithClaims(token, &roomAccessTokenClaims{}, func(t *jwt.Token) (any, error) {
		return s.jwtConfig.secret, nil
	}, options...)

	if err != nil {
		return nil, err
	}

	return t, nil
}

func (s service) IsValidRoomAccessToken(token *jwt.Token, roomId string) (valid bool, reason string, err error) {
	claims, ok := token.Claims.(*roomAccessTokenClaims)
	if !ok {
		return false, "", fmt.Errorf("failed to assert token's claims as room access token claims")
	}

	exp, err := claims.GetExpirationTime()
	if err != nil {
		return false, "", fmt.Errorf("failed to get token's expiration time: %w", err)
	}

	if time.Now().Unix() > exp.Unix() {
		return false, "expired token", nil
	}

	if claims.RoomId != roomId {
		return false, "wrong room id", nil
	}

	return true, "", nil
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

func (s service) ForgeUserToken(ctx context.Context, email, password string) (accessToken, refreshToken, refreshTokenExpiration string, err error) {
	user, err := s.store.Users().GetByEmail(ctx, email)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get user by email")
	}

	if err := user.Password.CheckPassword(password); err != nil {
		return "", "", "", fmt.Errorf("invalid password: %w", err)
	}

	accessToken, err = s.forgeAccessToken(user.Id)
	if err != nil {
		return "", "", "", err
	}

	rToken := store.RefreshToken{
		UserId:    user.Id,
		ExpiresAt: time.Now().Add((time.Hour * 24) * 30).Format(time.RFC3339),
	}

	if err := s.store.RefreshTokens().Create(ctx, &rToken); err != nil {
		return "", "", "", fmt.Errorf("failed to create refresh token")
	}

	return accessToken, rToken.Value, rToken.ExpiresAt, nil
}

func (s service) RefreshAccessToken(ctx context.Context, refreshToken string) (accessToken string, isValidToken bool, err error) {
	rToken, err := s.store.RefreshTokens().GetByValue(ctx, refreshToken)
	if err != nil {
		return "", false, fmt.Errorf("failed to get refresh token: %w", err)
	}

	t, err := time.Parse(time.RFC3339, rToken.ExpiresAt)
	if err != nil {
		return "", false, fmt.Errorf("failed to parse token expiration time: %w", err)
	}

	if t.Before(time.Now()) {
		s.store.RefreshTokens().DeleteByValue(ctx, rToken.Value)
		return "", false, nil
	}

	accessToken, err = s.forgeAccessToken(rToken.UserId)
	if err != nil {
		return "", false, err
	}

	return accessToken, true, nil
}

func (s service) ParseAccessToken(token string) (*jwt.Token, error) {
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

	return t, nil
}

func (s service) IsValidAccessToken(token *jwt.Token) (valid bool, reason string, err error) {
	exp, err := token.Claims.GetExpirationTime()
	if err != nil {
		return false, "", fmt.Errorf("failed to get token's expiration time: %w", err)
	}

	if time.Now().Unix() > exp.Unix() {
		return false, "expired token", nil
	}

	return true, "", nil
}

func NewService(store store.Store, secret []byte) service {
	return service{
		store: store,
		jwtConfig: jwtConfig{
			aud:    "gether",
			iss:    "gether",
			secret: secret,
		},
	}
}

func (s service) forgeAccessToken(userId string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userId,
		"exp": time.Now().Add(time.Minute * 4).Unix(),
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
