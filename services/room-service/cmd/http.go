package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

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

func newGetRoomHandler(s service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := r.PathValue("roomID")
		if roomID == "" {
			http.Error(w, "no 'roomID' path value provided", http.StatusBadRequest)
			return
		}

		roomIDasUint, err := strconv.ParseUint(roomID, 10, 64)
		if err != nil {
			http.Error(w, "'roomID' path value is not a non-zero integer", http.StatusBadRequest)
			return
		}

		ctx := r.Context()

		room, err := s.GetRoomByID(ctx, roomIDasUint)
		if err != nil {
			log.Printf("get room handler: failed to get room: %v\n", err)
			http.Error(w, fmt.Sprintf("failed to find room with id '%s'", roomID), http.StatusBadRequest)
			return
		}

		if err := shared.WriteJSON(w, http.StatusOK, room); err != nil {
			log.Printf("create room handler: failed to create room: %v\n", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}
}
