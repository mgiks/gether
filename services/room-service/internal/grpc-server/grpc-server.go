package grpcserver

import (
	"context"

	"github.com/mgiks/gether/services/room-service/internal/service"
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
	room, err := s.svc.CreateRoom(ctx, r.GetOwnerId(), r.GetMaxViewers())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &roomPb.CreateRoomResponse{Room: room.ToProto()}, nil
}

func (s roomServiceServer) JoinRoom(ctx context.Context, r *roomPb.JoinRoomRequest) (*roomPb.JoinRoomResponse, error) {
	if err := s.svc.JoinRoom(ctx, r.GetRoomId(), r.GetUserId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return nil, nil
}

func NewServer(svc service.Service) roomServiceServer {
	return roomServiceServer{
		svc: svc,
	}
}
