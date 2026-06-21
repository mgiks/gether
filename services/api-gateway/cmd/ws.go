package main

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/coder/websocket"
	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/proto/room"
)

type wsMsg struct {
	Type contracts.Contract `json:"type"`
	Data any                `json:"data"`
}

func handleRoomWebsocket(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("roomID")
	if roomID == "" {
		http.Error(w, "no 'roomID' path value provided", http.StatusBadRequest)
		return
	}

	roomIDasUint, err := strconv.ParseUint(roomID, 10, 64)
	if err != nil {
		http.Error(w, "'roomID' path value can not be parsed as an non-negative int", http.StatusBadRequest)
		return
	}

	userID := r.URL.Query().Get("userID")
	if userID == "" {
		http.Error(w, "no 'userID' query parameter provided", http.StatusBadRequest)
		return
	}

	userIDasUint, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		http.Error(w, "'userID' path value can not be parsed as an non-negative int", http.StatusBadRequest)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
	if err != nil {
		log.Printf("failed to establish ws conn: %v\n", err)
		return
	}

	defer conn.CloseNow()

	roomService, err := grpcclients.NewRoomServiceClient()
	if err != nil {
		log.Printf("handleCreateRoom: failed to create room service: %v\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	_, err = roomService.JoinRoom(r.Context(), &room.JoinRoomRequest{
		RoomId: roomIDasUint,
		UserId: userIDasUint,
	})

	if err != nil {
		log.Printf("handleRoomWebsocket: failed to join a room: %v\n", err)
		http.Error(w, "failed to join a room", http.StatusInternalServerError)
		return
	}

	ctx := context.Background()

	for {
		_, msg, err := conn.Read(ctx)
		if err != nil {
			break
		}
		log.Println(string(msg))
	}
}
