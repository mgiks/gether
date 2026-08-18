package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mgiks/gether/services/api-gateway/internal/validate"
	"github.com/mgiks/gether/shared/proto/auth"
	"github.com/mgiks/gether/shared/proto/room"
	"github.com/mgiks/gether/shared/proto/yt"
	"github.com/mgiks/gether/shared/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type createRoomPayload struct {
	MaxViewers int32 `json:"max_viewers" validate:"required"`
}

func (h transportHandler) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var payload createRoomPayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequestResponse(w, "invalid json")
		return
	}

	if errs := validate.Struct(payload); errs != nil {
		h.badRequestResponse(w, errs)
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
	Username string `json:"username" validate:"required,max=30"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,printascii,min=8,haslowercase,hasuppercase,hasdigit,hasspecialchar"`
}

func (h transportHandler) handleSignUpUser(w http.ResponseWriter, r *http.Request) {
	var payload registerUserPayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequestResponse(w, "invalid json")
		return
	}

	payload.Username = strings.TrimSpace(payload.Username)
	if errs := validate.Struct(payload); errs != nil {
		h.badRequestResponse(w, errs)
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

type loginUserRequestPayload struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type accessTokenResponsePayload struct {
	AccessToken *auth.AccessToken `json:"access_token"`
	User        *auth.User        `json:"user"`
}

func (h transportHandler) handleLogInUser(w http.ResponseWriter, r *http.Request) {
	var payload loginUserRequestPayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequestResponse(w, "invalid json")
		return
	}

	if errs := validate.Struct(payload); errs != nil {
		h.badRequestResponse(w, errs)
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
		Name:        "refresh_token",
		Value:       resp.RefreshToken.GetValue(),
		Path:        "/",
		Partitioned: true,
		Expires:     refreshTokenExpiration,
		HttpOnly:    true,
		SameSite:    http.SameSiteNoneMode,
		Secure:      true,
	}

	http.SetCookie(w, &refreshTokenCookie)

	err = jsonResponse(w, http.StatusCreated, accessTokenResponsePayload{AccessToken: resp.AccessToken, User: resp.User})
	if err != nil {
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
		if err := jsonResponse(w, http.StatusCreated, resp); err != nil {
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
		h.unauthorizedResponse(w, s.Message())
	default:
		h.internalServerError(w, r, fmt.Errorf("failed to refresh access token: %w", err))
	}
}

func (h transportHandler) handleCreateGuestToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	guestAuthCookie, err := r.Cookie("guest_auth")
	if err == nil {
		val, err := base64.StdEncoding.DecodeString(guestAuthCookie.Value)
		if err != nil {
			h.internalServerError(w, r, fmt.Errorf("failed to decode cookie value: %w", err))
			return
		}

		var guestAuth accessTokenResponsePayload
		if err := json.Unmarshal(val, &guestAuth); err != nil {
			h.internalServerError(w, r, fmt.Errorf("failed to unmarshal cookie value: %w", err))
			return
		}

		guestAuth.AccessToken.ExpiresInSeconds = time.Until(guestAuthCookie.Expires).Seconds()

		if err := jsonResponse(w, http.StatusCreated, guestAuth); err != nil {
			h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
		}

		return
	}

	resp, err := h.authService.ForgeGuestAccessToken(ctx, nil)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to forge guest token: %w", err))
		return
	}

	cookieValue, err := json.Marshal(resp)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to marshal 'forge guest access token' response: %w", err))
		return
	}

	// Needed since just storing a json string in a cookie
	// removes double quotes inside of the json string
	// thus making the json string invalid
	cookieValueInB64 := base64.StdEncoding.EncodeToString(cookieValue)

	guestTokenCookie := http.Cookie{
		Name:        "guest_auth",
		Value:       cookieValueInB64,
		Partitioned: true,
		Path:        "/",
		Expires:     time.Now().Add(time.Second * time.Duration(resp.AccessToken.ExpiresInSeconds)),
		HttpOnly:    true,
		SameSite:    http.SameSiteNoneMode,
		Secure:      true,
	}

	http.SetCookie(w, &guestTokenCookie)

	if err := jsonResponse(w, http.StatusCreated, resp); err != nil {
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

type createChatMessagePayload struct {
	Message string `json:"message" validate:"required,max=1000"`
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
		h.badRequestResponse(w, "no such room exists")
		return
	}

	userId, err := getUserIdFromContext(ctx)
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to get user id from context: %w", err))
		return
	}

	var payload createChatMessagePayload
	if err := readJson(w, r, &payload); err != nil {
		h.badRequestResponse(w, "invalid json")
		return
	}

	if errs := validate.Struct(payload); errs != nil {
		h.badRequestResponse(w, errs)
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

// Needed since there is a possibility of a valid
// empty "suggestions" field in protobuf-generated response
type getYtSearchSuggestionsResponse struct {
	Suggestions []string `json:"suggestions"`
}

func (h transportHandler) handleGetYtSearchSuggestions(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		h.badRequestResponse(w, "empty 'query' url parameter")
		return
	}

	ctx := r.Context()

	resp, err := h.ytService.GetSearchSuggestions(ctx, &yt.GetSearchSuggestionsRequest{Query: query})
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to get yt search suggestions: %w", err))
		return
	}

	var data getYtSearchSuggestionsResponse
	if len(resp.Suggestions) == 0 {
		data = getYtSearchSuggestionsResponse{Suggestions: []string{}}
	} else {
		data = getYtSearchSuggestionsResponse{Suggestions: resp.Suggestions}
	}

	if err := jsonResponse(w, http.StatusOK, data); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}

// Needed since there is a possibility of a valid
// empty "videos" field in protobuf-generated response
type getYtSearchResultsResponse struct {
	Videos types.Videos `json:"videos"`
}

func (h transportHandler) handleGetYtSearchResults(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		h.badRequestResponse(w, "empty 'query' url parameter")
		return
	}

	ctx := r.Context()

	resp, err := h.ytService.GetSearchResults(ctx, &yt.GetSearchResultsRequest{Query: query})
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to get yt search suggestions: %w", err))
		return
	}

	var data getYtSearchResultsResponse
	if len(resp.Videos) == 0 {
		data = getYtSearchResultsResponse{Videos: types.Videos{}}
	} else {
		vids := types.Videos{}
		for _, vid := range resp.Videos {
			vids = append(vids, types.Video{
				Title: vid.Title,
			})
		}
		data = getYtSearchResultsResponse{Videos: vids}
	}

	if err := jsonResponse(w, http.StatusOK, data); err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to write a response: %w", err))
	}
}
