package grpcclients

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/env"
	pb "github.com/mgiks/gether/shared/proto/room"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RoomServiceClient interface {
	pb.RoomServiceClient
	CloseConn() error
}

type roomServiceClient struct {
	rsc  pb.RoomServiceClient
	conn *grpc.ClientConn
}

func (c roomServiceClient) CreateRoom(ctx context.Context, in *pb.CreateRoomRequest, opts ...grpc.CallOption) (*pb.CreateRoomResponse, error) {
	return c.rsc.CreateRoom(ctx, in, opts...)
}

func (c roomServiceClient) JoinRoom(ctx context.Context, in *pb.JoinRoomRequest, opts ...grpc.CallOption) (*pb.JoinRoomResponse, error) {
	return c.rsc.JoinRoom(ctx, in, opts...)
}

func (c roomServiceClient) CloseConn() error {
	return c.conn.Close()
}

func NewRoomServiceClient() (roomServiceClient, error) {
	url := env.GetString("ROOM_SERVICE_URL", "room-service:9090")

	// TODO: add more proper client options
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	}

	conn, err := grpc.NewClient(url, opts...)
	if err != nil {
		return roomServiceClient{}, fmt.Errorf("failed to create grpc client: %w", err)
	}

	rsc := pb.NewRoomServiceClient(conn)

	return roomServiceClient{
		conn: conn,
		rsc:  rsc,
	}, nil
}
