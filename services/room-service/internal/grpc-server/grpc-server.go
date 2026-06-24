package grpcserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
	roomPb "github.com/mgiks/gether/shared/proto/room"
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
	rmq    messaging.RabbitMq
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
	viewerIds, err := s.svc.JoinRoom(ctx, r.GetRoomId(), r.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	data, err := json.Marshal(contracts.RoomEventViewersUpdatedData{
		ViewerIds: viewerIds,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	err = s.rmq.PublishWithContext(
		ctx,
		messaging.RoomExchange,
		string(contracts.RoomEventViewersUpdated),
		messaging.Message{
			RecipientIds: viewerIds,
			RoutingKey:   string(contracts.RoomEventViewersUpdated),
			Data:         data,
		},
	)

	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to publish message: %v", err.Error()))
	}

	s.logger.Infow("user joined room", "userId", r.UserId, "roomId", r.RoomId)

	return nil, nil
}

func NewServer(svc service.Service, logger logging.Logger, q messaging.RabbitMq) roomServiceServer {
	return roomServiceServer{
		svc:    svc,
		logger: logger,
		rmq:    q,
	}
}
