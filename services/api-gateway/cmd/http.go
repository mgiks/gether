package main

import (
	"log"
	"net/http"

	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/proto/room"
)

type createRoomPayload struct {
	OwnerID    uint64 `json:"owner_id"`
	MaxViewers uint32 `json:"max_viewers"`
}

func handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var payload createRoomPayload
	if err := readJSON(w, r, &payload); err != nil {
		log.Printf("handleCreateRoom: failed to read json: %v\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	roomService, err := grpcclients.NewRoomServiceClient()
	if err != nil {
		log.Printf("handleCreateRoom: failed to create room service: %v\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()

	resp, err := roomService.CreateRoom(ctx, &room.CreateRoomRequest{
		OwnerId:    payload.OwnerID,
		MaxViewers: payload.MaxViewers,
	})

	if err != nil {
		log.Printf("handleCreateRoom: failed to create room: %v\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusCreated, resp.GetRoom()); err != nil {
		log.Printf("handleCreateRoom: failed to write a response: %s\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
