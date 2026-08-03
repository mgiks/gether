package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/mgiks/gether/shared/proto/auth"
	"github.com/mgiks/gether/shared/proto/room"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

type registerUserPayload struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h transportHandler) handleSignUpUser(w http.ResponseWriter, r *http.Request) {
	var payload registerUserPayload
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

type loginUserPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type accessTokenPayload struct {
	AccessToken      string  `json:"access_token"`
	ExpiresInSeconds float64 `json:"expires_in_seconds"`
}

func (h transportHandler) handleLogInUser(w http.ResponseWriter, r *http.Request) {
	var payload loginUserPayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequestResponse(w, "invalid json")
		return
	}

	ctx := r.Context()

	resp, err := h.authService.ForgeUserTokenPair(ctx, &auth.ForgeUserTokenPairRequest{
		Email:    payload.Email,
		Password: payload.Password,
	})

	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to forge user token: %w", err))
		return
	}

	refreshTokenExpiration, err := time.Parse(time.RFC3339, resp.RefreshToken.GetExpiresAt())
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to parse refresh token expiration: %w", err))
		return
	}

	refreshTokenCookie := http.Cookie{
		Name:     "refresh_token",
		Value:    resp.RefreshToken.GetValue(),
		Path:     "/",
		Expires:  refreshTokenExpiration,
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
		Secure:   true,
	}

	http.SetCookie(w, &refreshTokenCookie)

	if err := jsonResponse(w,
		http.StatusCreated,
		accessTokenPayload{
			AccessToken:      resp.AccessToken.GetValue(),
			ExpiresInSeconds: resp.AccessToken.ExpiresInSeconds,
		}); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}

func (h transportHandler) handleRefreshAcessToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		h.unauthorizedResponse(w, "'refresh_token' cookie is not set")
		return
	}

	ctx := r.Context()

	resp, err := h.authService.RefreshUserAccessToken(ctx, &auth.RefreshUserAccessTokenRequest{
		RefreshToken: cookie.Value,
	})

	if err == nil {
		if err := jsonResponse(w, http.StatusCreated, accessTokenPayload{AccessToken: resp.AccessToken.GetValue()}); err != nil {
			h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
		}
		return
	}

	s, ok := status.FromError(err)
	if !ok {
		h.internalServerError(w, r, fmt.Errorf("incorrect grpc error format"))
		return
	}

	switch s.Code() {
	case codes.FailedPrecondition:
		h.unauthorizedResponse(w, s.String())
	default:
		h.internalServerError(w, r, fmt.Errorf("failed to refresh access token: %w", err))
	}
}

func (h transportHandler) handleCreateGuestToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	guestToken, err := r.Cookie("guest_token")
	if err == nil {
		if err := jsonResponse(w,
			http.StatusCreated, accessTokenPayload{
				AccessToken:      guestToken.Value,
				ExpiresInSeconds: time.Until(guestToken.Expires).Seconds(),
			}); err != nil {
			h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
		}
		return
	}

	resp, err := h.authService.ForgeGuestAccessToken(ctx, nil)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to forge guest token: %w", err))
		return
	}

	guestTokenCookie := http.Cookie{
		Name:     "guest_token",
		Value:    resp.AccessToken.GetValue(),
		Path:     "/",
		Expires:  time.Now().Add(time.Second * time.Duration(resp.AccessToken.ExpiresInSeconds)),
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
		Secure:   true,
	}

	http.SetCookie(w, &guestTokenCookie)

	if err := jsonResponse(w,
		http.StatusCreated,
		accessTokenPayload{
			AccessToken:      resp.AccessToken.Value,
			ExpiresInSeconds: resp.AccessToken.ExpiresInSeconds,
		}); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}

func (h transportHandler) handleCreateRoomEntryToken(w http.ResponseWriter, r *http.Request) {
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

	resp, err := h.roomService.ForgeRoomEntryToken(ctx, &room.ForgeRoomEntryTokenRequest{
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

type sendChatMessagePayload struct {
	Message string `json:"message"`
}

func (h transportHandler) handleCreateChatMessage(w http.ResponseWriter, r *http.Request) {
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

	var payload sendChatMessagePayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequestResponse(w, "invalid json")
		return
	}

	resp, err := h.roomService.CreateChatMessage(ctx, &room.CreateChatMessageRequest{
		RoomId:  roomId,
		UserId:  userId,
		Message: payload.Message,
	})

	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to send chat message: %w", err))
		return
	}

	if err := jsonResponse(w, http.StatusCreated, resp); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}
