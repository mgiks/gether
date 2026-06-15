package main

import (
	"log"
	"net/http"

	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared"
)

type createRoomPayload struct {
	OwnerID    uint64 `json:"owner_id"`
	MaxViewers uint64 `json:"max_viewers"`
}

func newCreateRoomHandler(s service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var payload createRoomPayload
		if err := shared.ReadJSON(w, r, &payload); err != nil {
			log.Printf("create room handler: failed to read json: %v\n", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		room := &store.Room{
			OwnerID:    payload.OwnerID,
			MaxViewers: payload.MaxViewers,
		}

		if err := s.CreateRoom(ctx, room); err != nil {
			log.Printf("create room handler: failed to create room: %v\n", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if err := shared.WriteJSON(w, http.StatusCreated, room); err != nil {
			log.Printf("create room handler: failed to create room: %v\n", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}
}
