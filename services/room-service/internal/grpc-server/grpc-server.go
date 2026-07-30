package grpcserver

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/shared/errs"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
	roomPb "github.com/mgiks/gether/shared/proto/room"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type roomServiceServer struct {
	roomPb.UnimplementedRoomServiceServer
	svc       service.Service
	logger    logging.Logger
	msgBroker messaging.MessageBroker
}

func (s roomServiceServer) CreateRoom(ctx context.Context, r *roomPb.CreateRoomRequest) (*roomPb.CreateRoomResponse, error) {
	room, err := s.svc.CreateRoom(ctx, r.GetOwnerId(), int(r.GetMaxViewers()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("room created", "roomId", room.Id, "ownerId", r.OwnerId)

	return &roomPb.CreateRoomResponse{Room: room.ToProto()}, nil
}

func (s roomServiceServer) GetRoomById(ctx context.Context, r *roomPb.GetRoomByIdRequest) (*roomPb.GetRoomByIdResponse, error) {
	room, err := s.svc.GetRoomById(ctx, r.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &roomPb.GetRoomByIdResponse{Room: room.ToProto()}, nil
}

func (s roomServiceServer) JoinRoom(ctx context.Context, r *roomPb.JoinRoomRequest) (*roomPb.JoinRoomResponse, error) {
	if err := s.svc.JoinRoom(ctx, r.GetRoomId(), r.GetUserId(), r.GetUserName()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("user joined room", "userId", r.UserId, "roomId", r.RoomId)

	return nil, nil
}

func (s roomServiceServer) SendChatMessage(ctx context.Context, r *roomPb.SendChatMessageRequest) (*roomPb.SendChatMessageResponse, error) {
	msg, err := s.svc.SendChatMessage(ctx, r.GetRoomId(), r.GetUserId(), r.GetMessage())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &roomPb.SendChatMessageResponse{ChatMessage: msg.ToProto()}, nil
}

func (s roomServiceServer) ForgeRoomEntryToken(ctx context.Context, r *roomPb.ForgeRoomEntryTokenRequest) (*roomPb.ForgeRoomEntryTokenResponse, error) {
	token, err := s.svc.ForgeRoomEntryToken(r.UserId, r.RoomId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &roomPb.ForgeRoomEntryTokenResponse{Token: token}, nil
}

func (s roomServiceServer) ValidateRoomEntryToken(ctx context.Context, r *roomPb.ValidateRoomEntryTokenRequest) (*roomPb.ValidateRoomEntryTokenResponse, error) {
	subject, err := s.svc.ValidateRoomEntryToken(r.Token, r.RoomId)
	if err != nil {
		switch err {
		case errs.ErrInvalidToken:
			return nil, errs.ErrGrpcInvalidToken
		case errs.ErrExpiredToken:
			return nil, errs.ErrGrpcExpiredToken
		case errs.ErrTokenRoomMismatch:
			return nil, errs.ErrGrpcTokenRoomMismatch
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &roomPb.ValidateRoomEntryTokenResponse{TokenSubject: subject}, nil
}

func NewServer(svc service.Service, logger logging.Logger, msgBroker messaging.MessageBroker) (roomServiceServer, error) {
	srv := roomServiceServer{
		svc:       svc,
		logger:    logger,
		msgBroker: msgBroker,
	}

	queues := []string{
		messaging.ChangeUserStateQueue,
		messaging.ChangeYtVideoStateQueue,
	}

	for _, queue := range queues {
		ctx := context.Background()

		msgs, err := srv.msgBroker.ConsumeMessages(ctx, queue)
		if err != nil {
			return roomServiceServer{}, fmt.Errorf("failed to start consuming messages: %w", err)
		}

		go func() {
			for msg := range msgs {
				logger.Debugw("message received", "type", msg.Type, "data", string(msg.Data))

				err := srv.svc.HandleRoomMessage(ctx,
					service.RoomMessage{
						SenderId: msg.SenderId,
						RoomId:   msg.Target.Ids[0],
						Type:     msg.Type,
						Data:     msg.Data,
					},
				)

				if err != nil {
					srv.logger.Errorw("failed to handle room message", "err", err)
				}
			}
		}()
	}

	return srv, nil
}
