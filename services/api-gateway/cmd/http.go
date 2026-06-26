package main

import (
	"fmt"
	"net/http"

	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/proto/room"
)

type createRoomPayload struct {
	OwnerID    uint64 `json:"owner_id"`
	MaxViewers uint32 `json:"max_viewers"`
}

func (h transportHandler) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var payload createRoomPayload
	if err := readJson(w, r, &payload); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	roomService, err := grpcclients.NewRoomServiceClient()
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create room service: %w", err))
		return
	}

	ctx := r.Context()

	resp, err := roomService.CreateRoom(ctx, &room.CreateRoomRequest{
		OwnerId:    payload.OwnerID,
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
