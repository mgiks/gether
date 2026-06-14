package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/services/room-service/internal/store"
)

// ID         uint64 `json:"id"`
// OwnerID    uint64 `json:"owner_id"`
// MaxViewers uint64 `json:"max_viewers"`
// RoomCode   []byte `json:"room_code"`

type createRoomPayload struct {
	OwnerID    uint64 `json:"owner_id"`
	MaxViewers uint64 `json:"max_viewers"`
}

func newCreateRoomHandler(s service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var payload createRoomPayload
		if err := readJSON(w, r, &payload); err != nil {
			log.Println("create room handler: failed to read json: %w", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		room := &store.Room{
			OwnerID:    payload.OwnerID,
			MaxViewers: payload.MaxViewers,
		}

		if err := s.CreateRoom(ctx, room); err != nil {
			log.Println("create room handler: failed to create room: %w", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if err := writeJSON(w, http.StatusCreated, room); err != nil {
			log.Println("create room handler: failed to create room: %w", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	var maxBytes int64 = 1_048_576 // 1 MB

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Errorf("failed to read body: %w", err)
	}

	if err := json.Unmarshal(body, dst); err != nil {
		fmt.Errorf("failed to unmarshal json: %w", err)
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.WriteHeader(status)
	w.Header().Set("Content-Type", "application/json")

	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}

	if _, err := w.Write(payload); err != nil {
		return fmt.Errorf("failed to write data to the connection: %w", err)
	}

	return nil
}
