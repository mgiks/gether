package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/coder/websocket"
	"github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/proto/room"
)

type wsMsg struct {
	Type contracts.Contract `json:"type"`
	Data any                `json:"data"`
}

func (h transportHandler) handleRoomWebsocket(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("roomID")
	if roomID == "" {
		h.badRequest(w, "no 'roomId' path value provided")
		return
	}

	roomIDasUint, err := strconv.ParseUint(roomID, 10, 64)
	if err != nil {
		h.badRequest(w, "'roomID' path value can not be parsed as an non-negative int")
		return
	}

	userID := r.URL.Query().Get("userID")
	if userID == "" {
		h.badRequest(w, "no 'userID' query parameter provided")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
	if err != nil {
		h.logger.Errorw("failed to establish ws conn", "err", err)
		return
	}

	defer conn.CloseNow()

	userIDasUint, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		h.badRequest(w, "'userID' path value can not be parsed as an non-negative int")
		return
	}

	roomService, err := grpcclients.NewRoomServiceClient()
	if err != nil {
		h.internalServerError(w, r, fmt.Errorf("failed to create room service: %w", err))
		return
	}

	_, err = roomService.JoinRoom(r.Context(), &room.JoinRoomRequest{
		RoomId: roomIDasUint,
		UserId: userIDasUint,
	})

	if err != nil {
		h.logger.Errorw("failed to join a room", "err", err)
		conn.Close(websocket.StatusInternalError, fmt.Sprintf("failed to join a room: %v\n", err))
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
