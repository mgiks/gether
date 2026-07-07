package main

import (
	"fmt"
	"net/http"
	"time"

	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/services/api-gateway/internal/middleware"
	"github.com/mgiks/gether/shared/proto/auth"
	"github.com/mgiks/gether/shared/proto/room"
)

type createRoomPayload struct {
	MaxViewers int32 `json:"max_viewers"`
}

func (h transportHandler) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var payload createRoomPayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequest(w, "invalid json")
		return
	}

	roomService, err := grpcclients.NewRoomServiceClient()
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create room service: %w", err))
		return
	}
	defer roomService.CloseConn()

	ctx := r.Context()

	ownerId, err := middleware.GetUserIdFromContext(ctx)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to get user id from context: %w", err))
		return
	}

	resp, err := roomService.CreateRoom(ctx, &room.CreateRoomRequest{
		OwnerId:    ownerId,
		MaxViewers: payload.MaxViewers,
	})

	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create room: %w", err))
		return
	}

	if err := writeJson(w, http.StatusCreated, resp.GetRoom()); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}

type createUserPayload struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h transportHandler) handleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var payload createUserPayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequest(w, "invalid json")
		return
	}

	authService, err := grpcclients.NewAuthServiceClient()
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create auth service: %w", err))
	}
	defer authService.CloseConn()

	ctx := r.Context()

	resp, err := authService.CreateUser(ctx, &auth.CreateUserRequest{
		Username: payload.Username,
		Email:    payload.Email,
		Password: payload.Password,
	})

	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create user: %w", err))
		return
	}

	if err := writeJson(w, http.StatusCreated, resp.GetUser()); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}

func (h transportHandler) handleGetGuestToken(w http.ResponseWriter, r *http.Request) {
	authService, err := grpcclients.NewAuthServiceClient()
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create auth service: %w", err))
		return
	}
	defer authService.CloseConn()

	ctx := r.Context()

	tokenCookie, err := r.Cookie("auth_token")
	if err == nil {
		_, err := authService.ParseToken(ctx, &auth.ParseTokenRequest{Token: tokenCookie.Value})
		if err == nil {
			w.WriteHeader(http.StatusOK)
			return
		}
	}

	resp, err := authService.ForgeGuestToken(ctx, nil)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to forge guest token: %w", err))
		return
	}

	cookie := http.Cookie{
		Name:     "auth_token",
		Value:    resp.GetToken(),
		HttpOnly: true,
		Expires:  time.Now().Add(time.Hour * 24),
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, &cookie)
}
