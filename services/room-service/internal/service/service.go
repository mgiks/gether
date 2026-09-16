package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	roommanager "github.com/mgiks/gether/services/room-service/internal/room-manager"
	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/errs"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
	videoplaystate "github.com/mgiks/gether/shared/video-play-state"
)

var ErrTokenRoomMismatch = fmt.Errorf("token is not meant for this room")

type Service interface {
	CreateRoom(ctx context.Context, ownerId string, maxViewers int) (*store.Room, error)
	GetRoomById(ctx context.Context, id string) (*store.Room, error)
	JoinRoom(ctx context.Context, roomId, userId, userName string) error

	CreateChatMessage(ctx context.Context, roomId, userId, content string) (*store.ChatMessage, error)

	ForgeRoomEntryToken(userId, roomId string) (string, error)
	ValidateRoomEntryToken(token, roomId string) (tokenSubject string, err error)

	HandleRoomMessage(ctx context.Context, msg RoomMessage) error
}

type RoomMessage struct {
	SenderId string
	RoomId   string
	Type     contracts.Contract
	Data     json.RawMessage
}

type service struct {
	store     store.Store
	logger    logging.Logger
	msgBroker messaging.MessageBroker
	roomMngr  roommanager.RoomManager
	jwtConfig jwtConfig
}

type jwtConfig struct {
	aud    string
	iss    string
	secret []byte
}

func (s service) CreateRoom(ctx context.Context, ownerId string, maxViewers int) (*store.Room, error) {
	room := &store.Room{
		OwnerId:    ownerId,
		MaxViewers: maxViewers,
	}

	if err := s.store.Room().Create(ctx, room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s service) GetRoomById(ctx context.Context, id string) (*store.Room, error) {
	room, err := s.store.Room().GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &room, nil
}

func (s service) JoinRoom(ctx context.Context, roomId, userId, userName string) error {
	room, exists := s.roomMngr.GetLiveRoom(roomId)
	if !exists {
		r, err := s.store.Room().GetByID(ctx, roomId)
		if err != nil {
			return fmt.Errorf("failed to get room by id '%v': %w", roomId, err)
		}

		room = s.roomMngr.NewLiveRoom(roomId, r.OwnerId, r.MaxViewers, s.logger, s.msgBroker)
	}

	if err := room.AddUser(ctx, userId, userName); err != nil {
		return fmt.Errorf("failed to add user to room: %w", err)
	}

	go func() {
		ctx := context.Background()

		user, err := room.User(userId)
		if err != nil {
			return
		}

		if err := room.PingUser(ctx, userId); err != nil {
			return
		}

		dur := time.Second * 10
		t := time.NewTimer(dur)

		defer room.RemoveUser(ctx, userId)

		for {
			select {
			case <-t.C:
			case <-user.Disconnected():
				return
			}

			if pinged, err := room.IsUserPinged(userId); err != nil || pinged {
				return
			}

			if err := room.PingUser(ctx, userId); err != nil {
				return
			}

			t.Reset(dur)
		}
	}()

	msgType := contracts.RoomEventYtVideoSet

	data, err := json.Marshal(contracts.RoomEventYtVideoSetData{VideoId: room.VideoId()})
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	err = s.msgBroker.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Targets: []string{userId},
		Type:    msgType,
		Data:    data,
	})

	if err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
	}

	switch room.VideoPlayState() {
	case videoplaystate.VideoPlaying:
		msgType = contracts.RoomEventYtVideoPlayed
		data, err = json.Marshal(contracts.RoomEventYtVideoPlayedData{
			SecondsElapsed: room.VideoSecondsElapsed(),
		})
	case videoplaystate.VideoPaused:
		msgType = contracts.RoomEventYtVideoPaused
		data, err = json.Marshal(contracts.RoomEvenYtVideoPausedData{
			SecondsElapsed: room.VideoSecondsElapsed(),
		})
	case videoplaystate.VideoEnded:
		msgType = contracts.RoomEventYtVideoEnded
		data, err = json.Marshal(contracts.RoomEventYtVideoEndedData{
			SecondsElapsed: room.VideoSecondsElapsed(),
		})
	}

	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	err = s.msgBroker.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Targets: []string{userId},
		Type:    msgType,
		Data:    data,
	})

	if err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
	}

	msgs, err := s.store.ChatMessage().GetByRoomId(ctx, roomId)
	if err != nil {
		return nil
	}

	msgsToSend := make([]contracts.Message, len(msgs))
	for i, msg := range msgs {
		msgsToSend[i] = contracts.Message{
			UserId:  msg.UserId,
			Content: msg.Content,
			SentAt:  msg.CreatedAt,
		}
	}

	data, err = json.Marshal(contracts.RoomEventChatMessagesReceivedData{Messages: msgsToSend})
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	msgType = contracts.RoomEventChatMessagesReceived

	err = s.msgBroker.PublishToRoomExchangeWithContext(ctx, messaging.Message{
		Targets: []string{userId},
		Type:    msgType,
		Data:    data,
	})

	if err != nil {
		return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
	}

	return nil
}

func (s service) CreateChatMessage(ctx context.Context, roomId, userId, content string) (*store.ChatMessage, error) {
	room, exists := s.roomMngr.GetLiveRoom(roomId)
	if !exists {
		return nil, fmt.Errorf("failed to get live room by id '%v'", roomId)
	}

	msg := &store.ChatMessage{
		UserId:  userId,
		RoomId:  roomId,
		Content: content,
	}

	if err := s.store.ChatMessage().Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to create chat message: %w", err)
	}

	msgToSend := contracts.Message{
		UserId:  userId,
		Content: content,
		SentAt:  msg.CreatedAt,
	}

	data, err := json.Marshal(contracts.RoomEventChatMessagesReceivedData{
		Messages: []contracts.Message{msgToSend},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	msgType := contracts.RoomEventChatMessagesReceived
	if err := room.PublishToUsers(ctx, msgType, data); err != nil {
		return nil, fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
	}

	return msg, nil
}

func (s service) ForgeRoomEntryToken(userId, roomId string) (string, error) {
	return s.forgeRoomEntryToken(userId, roomId)
}

func (s service) ValidateRoomEntryToken(token, roomId string) (tokenSubject string, err error) {
	t, err := s.parseRoomEntryToken(token)
	if err != nil {
		return "", errs.ErrInvalidToken
	}

	claims, ok := t.Claims.(*roomEntryTokenClaims)
	if !ok {
		return "", fmt.Errorf("failed to assert token's claims as room entry token claims")
	}

	if claims.RoomId != roomId {
		return "", ErrTokenRoomMismatch
	}

	exp, err := claims.GetExpirationTime()
	if err != nil {
		return "", fmt.Errorf("failed to get token's expiration time: %w", err)
	}

	if exp.Before(time.Now()) {
		return "", errs.ErrExpiredToken
	}

	sub, err := claims.GetSubject()
	if err != nil {
		return "", fmt.Errorf("failed to get token's subject: %w", err)
	}

	return sub, nil
}

func (s service) HandleRoomMessage(ctx context.Context, msg RoomMessage) error {
	room, exists := s.roomMngr.GetLiveRoom(msg.RoomId)
	if !exists {
		return fmt.Errorf("room with id '%v' does not exist", msg.RoomId)
	}

	if !isMessageAllowed(msg.Type, msg.SenderId, room) {
		return nil
	}

	switch msg.Type {
	case contracts.RoomCmdSetYtVideo:
		var payload contracts.RoomCmdSetYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoId(payload.VideoId, msg.Type)
		room.SetVideoPlayState(videoplaystate.VideoUnstarted, msg.Type)
		room.SetVideoSecondsElapsed(0, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoSetData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoSet
		if err := room.PublishToUsers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdPlayYtVideo:
		var payload contracts.RoomCmdPlayYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoPlayState(videoplaystate.VideoPlaying, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed+room.Owner().RttInMs()/1000/2, msg.Type)

		for id, viewer := range room.Viewers() {
			data, err := json.Marshal(contracts.RoomEventYtVideoPlayedData{
				SecondsElapsed: payload.SecondsElapsed + viewer.RttInMs()/1000/2,
			})
			if err != nil {
				return fmt.Errorf("failed to marshal message: %w", err)
			}

			msgType := contracts.RoomEventYtVideoPlayed

			err = s.msgBroker.PublishToRoomExchangeWithContext(ctx, messaging.Message{
				Targets: []string{id},
				Type:    msgType,
				Data:    data,
			})

			if err != nil {
				return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
			}
		}

	case contracts.RoomCmdPauseYtVideo:
		var payload contracts.RoomCmdPauseYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoPlayState(videoplaystate.VideoPaused, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEvenYtVideoPausedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoPaused
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdEndYtVideo:
		var payload contracts.RoomCmdEndYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoPlayState(videoplaystate.VideoEnded, msg.Type)
		room.SetVideoSecondsElapsed(payload.SecondsElapsed, msg.Type)

		data, err := json.Marshal(contracts.RoomEventYtVideoEndedData(payload))
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		msgType := contracts.RoomEventYtVideoEnded
		if err := room.PublishToViewers(ctx, msgType, data); err != nil {
			return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
		}

	case contracts.RoomCmdSeekYtVideo:
		var payload contracts.RoomCmdSeekYtVideoData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoSecondsElapsed(payload.SecondToSeekTo+room.Owner().RttInMs()/1000/2, msg.Type)

		for id, viewer := range room.Viewers() {
			data, err := json.Marshal(contracts.RoomEventYtVideoSeekedData{
				SecondToSeekTo: payload.SecondToSeekTo + viewer.RttInMs()/1000/2,
			})
			if err != nil {
				return fmt.Errorf("failed to marshal message: %w", err)
			}

			msgType := contracts.RoomEventYtVideoSeeked

			err = s.msgBroker.PublishToRoomExchangeWithContext(ctx, messaging.Message{
				Targets: []string{id},
				Type:    msgType,
				Data:    data,
			})

			if err != nil {
				return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
			}
		}

	case contracts.RoomEventUserDisconnected:
		var payload contracts.RoomEventUserDisconnectedData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		if err := room.RemoveUser(ctx, payload.UserId); err != nil {
			return fmt.Errorf("failed to remove user: '%v'", err)
		}

		if len(room.Users()) == 0 {
			s.roomMngr.DeleteLiveRoom(msg.RoomId)
		}

	// TODO: remove in the future,
	case contracts.RoomResponsePlayerState:
		var payload contracts.RoomResponsePlayerStateData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		room.SetVideoId(payload.YtVideoId, msg.Type)
		room.SetVideoPlayState(payload.PlayState, msg.Type)

		secondsElapsed := payload.SecondsElapsed
		if payload.PlayState == videoplaystate.VideoPlaying {
			secondsElapsed += room.Owner().RttInMs() / 1000 / 2
		}
		room.SetVideoSecondsElapsed(secondsElapsed, msg.Type)

		for id, viewer := range room.Viewers() {
			data, err := json.Marshal(contracts.RoomEventPlayerStateChangedData{
				SecondsElapsed: payload.SecondsElapsed + viewer.RttInMs()/1000/2,
			})
			if err != nil {
				return fmt.Errorf("failed to marshal message: %w", err)
			}

			msgType := contracts.RoomEventPlayerStateChanged

			err = s.msgBroker.PublishToRoomExchangeWithContext(ctx, messaging.Message{
				Targets: []string{id},
				Type:    msgType,
				Data:    data,
			})

			if err != nil {
				return fmt.Errorf("failed to publish message with type '%v': %w", msgType, err)
			}
		}

	case contracts.RoomResponsePong:
		var payload contracts.RoomResponsePongData
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return fmt.Errorf("failed to unmarshal message: %w", err)
		}

		pingStart, err := time.Parse(time.RFC3339, payload.Timestamp)
		if err != nil {
			return fmt.Errorf("failed to parse pong timestamp")
		}

		user, err := room.User(msg.SenderId)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}

		// Formula from https://tcpcc.systemsapproach.org/algorithm.html#original-algorithm
		a := 0.8
		estimatedRtt := user.RttInMs()
		sampleRtt := float64(time.Now().UTC().Sub(pingStart).Milliseconds())
		newRtt := a*estimatedRtt + (1-a)*sampleRtt

		user.SetRttInMs(newRtt)
		user.Pong()
	}

	return nil
}

type isOwnerer interface {
	IsOwner(userId string) bool
}

func isMessageAllowed(msgType contracts.Contract, senderId string, room isOwnerer) bool {
	switch msgType {
	case contracts.RoomCmdSetYtVideo,
		contracts.RoomCmdPlayYtVideo,
		contracts.RoomCmdPauseYtVideo,
		contracts.RoomCmdEndYtVideo,
		contracts.RoomCmdSeekYtVideo,
		contracts.RoomResponsePlayerState:
		return room.IsOwner(senderId)
	case contracts.RoomEventUserDisconnected,
		contracts.RoomResponsePong:
		return true
	}
	return false
}

func NewService(store store.Store, roomMngr roommanager.RoomManager, logger logging.Logger, msgBroker messaging.MessageBroker, secret []byte) service {
	return service{
		store:     store,
		logger:    logger,
		msgBroker: msgBroker,
		roomMngr:  roomMngr,
		jwtConfig: jwtConfig{
			aud:    "gether",
			iss:    "gether",
			secret: secret,
		},
	}
}

type roomEntryTokenClaims struct {
	RoomId string `json:"room_id"`
	jwt.RegisteredClaims
}

func (s service) forgeRoomEntryToken(userId, roomId string) (string, error) {
	claims := roomEntryTokenClaims{
		roomId,
		jwt.RegisteredClaims{
			Subject:   userId,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Second * 30)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    s.jwtConfig.iss,
			Audience:  jwt.ClaimStrings([]string{s.jwtConfig.aud}),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return t.SignedString(s.jwtConfig.secret)
}

func (s service) parseRoomEntryToken(token string) (*jwt.Token, error) {
	t, err := jwt.ParseWithClaims(token, &roomEntryTokenClaims{}, func(t *jwt.Token) (any, error) {
		return s.jwtConfig.secret, nil
	}, s.jwtParserOptions()...)

	if err != nil {
		return nil, err
	}

	return t, nil
}

func (s service) jwtParserOptions() []jwt.ParserOption {
	return []jwt.ParserOption{
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithNotBeforeRequired(),
		jwt.WithIssuer(s.jwtConfig.iss),
		jwt.WithAudience(),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	}

}
