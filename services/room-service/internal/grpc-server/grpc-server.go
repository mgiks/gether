package grpcserver

import (
	"context"

	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/services/room-service/internal/store"
	roomPb "github.com/mgiks/gether/shared/proto/room"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RoomServiceServer interface {
	roomPb.UnimplementedRoomServiceServer
}

type roomServiceServer struct {
	roomPb.UnimplementedRoomServiceServer
	svc service.Service
}

func (s roomServiceServer) CreateRoom(ctx context.Context, r *roomPb.CreateRoomRequest) (*roomPb.CreateRoomResponse, error) {
	room := &store.Room{
		OwnerId:    r.OwnerId,
		MaxViewers: r.MaxViewers,
	}

	if err := s.svc.CreateRoom(ctx, room); err != nil {
		return nil, status.Errorf(codes.Internal, "service failed to create room: %v\n", err)
	}

	return &roomPb.CreateRoomResponse{Room: room.ToProto()}, nil
}

func (s roomServiceServer) GetRoom(ctx context.Context, r *roomPb.GetRoomRequest) (*roomPb.GetRoomResponse, error) {
	room, err := s.svc.GetRoomByID(ctx, r.RoomId)

	if err != nil {
		return nil, status.Errorf(codes.NotFound, "service failed to find room: %v\n", err)
	}

	return &roomPb.GetRoomResponse{Room: room.ToProto()}, nil
}

func NewServer(svc service.Service) roomServiceServer {
	return roomServiceServer{
		svc: svc,
	}
}
