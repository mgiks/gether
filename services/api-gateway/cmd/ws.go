package main

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/coder/websocket"
	"github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/messaging"
	"github.com/mgiks/gether/shared/proto/room"
)

type wsMsg struct {
	Type contracts.Contract `json:"type"`
	Data json.RawMessage    `json:"data"`
}

func (h transportHandler) newRoomWebsocketHandler() (http.HandlerFunc, error) {
	queues := []string{
		messaging.NotifyViewerJoinedQueue,
		messaging.NotifyYtVideoSetQueue,
		messaging.NotifyYtVideoStateChangedQueue,
		messaging.SendQueryQueue,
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

		userId := r.URL.Query().Get("userId")
		if userId == "" {
			h.badRequest(w, "no 'userId' query parameter provided")
			return
		}

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
		if err != nil {
			h.logger.Errorw("failed to establish ws conn", "err", err)
			return
		}

		h.wsManager.AddConn(userId, conn)
		defer h.wsManager.RemoveAndCloseConn(userId)

		roomService, err := grpcclients.NewRoomServiceClient()
		if err != nil {
			h.logger.Errorw("failed to create room service", "err", err)
			return
		}

		_, err = roomService.JoinRoom(r.Context(), &room.JoinRoomRequest{
			RoomId: roomId,
			UserId: userId,
		})

		if err != nil {
			h.logger.Errorw("failed to join a room", "err", err)
			return
		}

		ctx := context.Background()

		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				break
			}

			var msg wsMsg
			if err := json.Unmarshal(data, &msg); err != nil {
				continue
			}

			switch msg.Type {
			case contracts.RoomCmdSetYtVideo,
				contracts.RoomCmdPlayYtVideo,
				contracts.RoomCmdPauseYtVideo,
				contracts.RoomCmdSeekYtVideo,
				contracts.RoomStateYtVideoProgress:

				h.logger.Debugw("ws message received", "msg", msg.Type, "data", string(msg.Data))

				err := h.rmq.PublishWithContext(ctx,
					messaging.RoomExchange,
					msg.Type,
					messaging.Message{
						Target: messaging.MessageTarget{
							Type: "room",
							Ids:  []string{roomId},
						},
						Type:     msg.Type,
						Data:     msg.Data,
						SenderId: userId,
					},
				)

				if err != nil {
					continue
				}
			}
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
				for _, id := range msg.Target.Ids {
					m, err := json.Marshal(wsMsg{
						Type: msg.Type,
						Data: msg.Data,
					})

					if err != nil {
						continue
					}

					if err := h.wsManager.WriteMsgToConn(context.Background(), id, m); err != nil {
						continue
					}

					h.logger.Debugw("ws message sent", "msg", msg.Type, "data", string(msg.Data))
				}
			}
		}()
	}

	return nil
}
