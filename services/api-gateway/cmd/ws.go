package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"net/http"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/errs"
	"github.com/mgiks/gether/shared/messaging"
	"github.com/mgiks/gether/shared/proto/room"
)

type wsMsg struct {
	Type contracts.Contract `json:"type"`
	Data json.RawMessage    `json:"data"`
}

func (h transportHandler) newRoomWebsocketHandler() (http.HandlerFunc, error) {
	queues := []string{
		messaging.NotifyUserStateChangedQueue,
		messaging.NotifyYtVideoStateChangedQueue,
		messaging.NotifyMessageReceivedQueue,
		messaging.QueryQueue,
	}

	if err := h.consumeMessages(queues); err != nil {
		h.logger.Errorw("failed to start consuming messages", "err", err)
		return nil, err
	}

	return func(w http.ResponseWriter, r *http.Request) {
		roomId := r.PathValue("roomId")
		if roomId == "" {
			h.badRequestResponse(w, "no 'roomId' path value provided")
			return
		}

		token := r.URL.Query().Get("entry_token")
		if token == "" {
			h.badRequestResponse(w, "no 'access_token' query string provided")
			return
		}

		userName := r.URL.Query().Get("user_name")
		if userName == "" {
			h.badRequestResponse(w, "no 'user_name' query parameter provided")
			return
		}

		ctx := r.Context()

		resp, err := h.roomService.ValidateRoomEntryToken(ctx, &room.ValidateRoomEntryTokenRequest{
			Token:  token,
			RoomId: roomId,
		})

		if err != nil {
			switch {
			case errors.Is(err, errs.ErrGrpcInvalidToken):
				h.unauthorizedResponse(w, errs.ErrInvalidToken.Error())
			case errors.Is(err, errs.ErrGrpcExpiredToken):
				h.unauthorizedResponse(w, errs.ErrExpiredToken.Error())
			case errors.Is(err, errs.ErrGrpcTokenRoomMismatch):
				h.unauthorizedResponse(w, errs.ErrTokenRoomMismatch.Error())
			default:
				h.internalServerError(w, r, fmt.Errorf("failed to validate room entry token: %w", err))
			}
			return
		}

		userId := resp.GetTokenSubject()

		conn, err := h.wsManager.AcceptAndAddConn(userId, w, r)
		if err != nil {
			h.logger.Errorw("failed to establish ws conn", "err", err)
			return
		}

		defer func() {
			h.wsManager.RemoveAndCloseConn(userId)

			data, err := json.Marshal(contracts.RoomEventUserDisconnectedData{UserId: userId})
			if err != nil {
				h.logger.Errorw("failed to marshal user disconnected message data", "err", err)
				return
			}

			err = h.msgBroker.PublishWithContext(context.Background(),
				messaging.RoomExchange,
				contracts.RoomEventUserDisconnected,
				messaging.Message{
					Type: contracts.RoomEventUserDisconnected,
					Target: messaging.MessageTarget{
						Type: "room",
						Ids:  []string{roomId},
					},
					Data: data,
				},
			)

			h.logger.Infow("user disconnected from room", "userId", userId, "userName", userName, "roomId", roomId)

			if err != nil {
				h.logger.Errorw("failed to publish user disconnected message", "err", err)
			}
		}()

		_, err = h.roomService.JoinRoom(r.Context(), &room.JoinRoomRequest{
			RoomId:   roomId,
			UserId:   userId,
			UserName: userName,
		})

		if err != nil {
			h.logger.Errorw("failed to join a room", "err", err)
			return
		}

		ctx, cancel := context.WithCancel(context.Background())

		go func() {
			if err := heartbeat(ctx, conn, time.Second*10); err != nil {
				cancel()
			}
		}()

		for {
			var msg wsMsg
			if err := wsjson.Read(ctx, conn, &msg); err != nil {
				break
			}

			switch msg.Type {
			case contracts.RoomCmdSetYtVideo,
				contracts.RoomCmdPlayYtVideo,
				contracts.RoomCmdPauseYtVideo,
				contracts.RoomCmdEndYtVideo,
				contracts.RoomCmdSeekYtVideo,
				contracts.RoomInfoPlayerState:

				h.logger.Debugw("ws message received", "msg", msg.Type, "data", string(msg.Data))

				err := h.msgBroker.PublishWithContext(ctx,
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
		msgs, err := h.msgBroker.ConsumeMessages(context.Background(), queue)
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

func heartbeat(ctx context.Context, conn *websocket.Conn, delay time.Duration) error {
	t := time.NewTimer(delay)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}

		ctx, cancel := context.WithTimeout(ctx, delay)
		defer cancel()

		if err := conn.Ping(ctx); err != nil {
			return fmt.Errorf("failed to receive pong from conn: %w", err)
		}

		t.Reset(delay)
	}
}
