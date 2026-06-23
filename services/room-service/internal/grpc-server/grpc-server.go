package grpcserver

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/logging"
	roomPb "github.com/mgiks/gether/shared/proto/room"
	"github.com/mgiks/gether/shared/rmq"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RoomServiceServer interface {
	roomPb.UnimplementedRoomServiceServer
}

type roomServiceServer struct {
	roomPb.UnimplementedRoomServiceServer
	svc    service.Service
	logger logging.Logger
	q      rmq.RabbitMq
}

func (s roomServiceServer) CreateRoom(ctx context.Context, r *roomPb.CreateRoomRequest) (*roomPb.CreateRoomResponse, error) {
	room, err := s.svc.CreateRoom(ctx, r.GetOwnerId(), r.GetMaxViewers())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("room created", "roomId", room.Id, "ownerId", r.OwnerId)

	return &roomPb.CreateRoomResponse{Room: room.ToProto()}, nil
}

func (s roomServiceServer) JoinRoom(ctx context.Context, r *roomPb.JoinRoomRequest) (*roomPb.JoinRoomResponse, error) {
	if err := s.svc.JoinRoom(ctx, r.GetRoomId(), r.GetUserId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	err := s.q.PublishWithContext(
		ctx,
		rmq.RoomExchange,
		string(contracts.RoomEventViewerJoined),
		contracts.RoomEventViewerJoinedData{
			UserId: r.UserId,
		},
	)

	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to publish message: %v", err.Error()))
	}

	s.logger.Infow("user joined room", "userId", r.UserId, "roomId", r.RoomId)

	return nil, nil
}

func NewServer(svc service.Service, logger logging.Logger, q rmq.RabbitMq) roomServiceServer {
	return roomServiceServer{
		svc:    svc,
		logger: logger,
		q:      q,
	}
}
