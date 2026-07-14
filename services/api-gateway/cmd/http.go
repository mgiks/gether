package main

import (
	"fmt"
	"net/http"

	"github.com/mgiks/gether/shared/proto/auth"
	"github.com/mgiks/gether/shared/proto/room"
)

type createRoomPayload struct {
	MaxViewers int32 `json:"max_viewers"`
}

func (h transportHandler) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var payload createRoomPayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequestResponse(w, "invalid json")
		return
	}

	ctx := r.Context()

	ownerId, err := getUserIdFromContext(ctx)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to get user id from context: %w", err))
		return
	}

	resp, err := h.roomService.CreateRoom(ctx, &room.CreateRoomRequest{
		OwnerId:    ownerId,
		MaxViewers: payload.MaxViewers,
	})

	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create room: %w", err))
		return
	}

	if err := jsonResponse(w, http.StatusCreated, resp.GetRoom()); err != nil {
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
		h.badRequestResponse(w, "invalid json")
		return
	}

	ctx := r.Context()

	resp, err := h.authService.CreateUser(ctx, &auth.CreateUserRequest{
		Username: payload.Username,
		Email:    payload.Email,
		Password: payload.Password,
	})

	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create user: %w", err))
		return
	}

	if err := jsonResponse(w, http.StatusCreated, resp.GetUser()); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}

func (h transportHandler) handleCreateGuestToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	resp, err := h.authService.ForgeGuestToken(ctx, nil)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to forge guest token: %w", err))
		return
	}

	if err := jsonResponse(w, http.StatusCreated, resp); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}

func (h transportHandler) handleCreateRoomAccessToken(w http.ResponseWriter, r *http.Request) {
	roomId := r.PathValue("roomId")
	if roomId == "" {
		h.badRequestResponse(w, "'roomId' path value missing")
		return
	}

	ctx := r.Context()

	_, err := h.roomService.GetRoomById(ctx, &room.GetRoomByIdRequest{Id: roomId})
	if err != nil {
		fmt.Println(err)
		h.badRequestResponse(w, "no such room exists")
		return
	}

	userId, err := getUserIdFromContext(ctx)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to get user id from context: %w", err))
		return
	}

	resp, err := h.authService.ForgeRoomAccessToken(ctx, &auth.ForgeRoomAccessTokenRequest{
		RoomId: roomId,
		UserId: userId,
	})

	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to forge room access token: %w", err))
		return
	}

	if err := jsonResponse(w, http.StatusCreated, resp); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}
