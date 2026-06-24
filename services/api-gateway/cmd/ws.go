package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/coder/websocket"
	"github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/messaging"
	"github.com/mgiks/gether/shared/proto/room"
)

type wsMsg struct {
	Type contracts.Contract `json:"type"`
	Data any                `json:"data"`
}

func (h transportHandler) newRoomWebsocketHandler() (http.HandlerFunc, error) {
	queues := []string{
		messaging.NotifyViewerJoinedQueue,
	}

	if err := h.consumeMessages(queues); err != nil {
		h.logger.Errorw("failed to start consuming messages", "err", err)
		return nil, err
	}

	return func(w http.ResponseWriter, r *http.Request) {
		roomId := r.PathValue("roomId")
		if roomId == "" {
			h.badRequest(w, "no 'roomId' path value provided")
			return
		}

		roomIdAsUint, err := strconv.ParseUint(roomId, 10, 64)
		if err != nil {
			h.badRequest(w, "'roomId' path value can not be parsed as an non-negative int")
			return
		}

		userId := r.URL.Query().Get("userId")
		if userId == "" {
			h.badRequest(w, "no 'userId' query parameter provided")
			return
		}

		userIdAsUint, err := strconv.ParseUint(userId, 10, 64)
		if err != nil {
			h.badRequest(w, "'userID' path value can not be parsed as an non-negative int")
			return
		}

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
		if err != nil {
			h.logger.Errorw("failed to establish ws conn", "err", err)
			return
		}

		h.wsManager.AddConn(userIdAsUint, conn)
		defer h.wsManager.RemoveAndCloseConn(userIdAsUint)

		roomService, err := grpcclients.NewRoomServiceClient()
		if err != nil {
			h.logger.Errorw("failed to create room service", "err", err)
			return
		}

		_, err = roomService.JoinRoom(r.Context(), &room.JoinRoomRequest{
			RoomId: roomIdAsUint,
			UserId: userIdAsUint,
		})

		if err != nil {
			h.logger.Errorw("failed to join a room", "err", err)
			return
		}

		ctx := context.Background()

		for {
			_, msg, err := conn.Read(ctx)
			if err != nil {
				break
			}

			h.logger.Info(string(msg))
		}
	}, nil
}

func (h transportHandler) consumeMessages(queues []string) error {
	for _, queue := range queues {
		msgs, err := h.rmq.ConsumeMessages(context.Background(), queue)
		if err != nil {
			return err
		}

		go func() {
			for msg := range msgs {
				for _, id := range msg.RecipientIds {
					m, err := json.Marshal(wsMsg{
						Type: msg.Type,
						Data: msg.Data,
					})

					if err != nil {
						continue
					}

					h.wsManager.WriteMsgToConn(context.Background(), id, m)
				}
			}
		}()

	}

	return nil
}
