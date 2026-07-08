package grpcclients

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/env"
	pb "github.com/mgiks/gether/shared/proto/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type authServiceClient struct {
	asc  pb.AuthServiceClient
	conn *grpc.ClientConn
}

func (c authServiceClient) CreateUser(ctx context.Context, in *pb.CreateUserRequest, opts ...grpc.CallOption) (*pb.CreateUserResponse, error) {
	return c.asc.CreateUser(ctx, in, opts...)
}

func (c authServiceClient) ForgeGuestToken(ctx context.Context, in *pb.ForgeGuestTokenRequest, opts ...grpc.CallOption) (*pb.ForgeGuestTokenResponse, error) {
	return c.asc.ForgeGuestToken(ctx, in, opts...)
}

func (c authServiceClient) ValidateToken(ctx context.Context, in *pb.ValidateTokenRequest, opts ...grpc.CallOption) (*pb.ValidateTokenResponse, error) {
	return c.asc.ValidateToken(ctx, in, opts...)
}

func (c authServiceClient) CloseConn() error {
	return c.conn.Close()
}

func NewAuthServiceClient() (authServiceClient, error) {
	url := env.GetString("AUTH_SERVICE_URL", "auth-service:9091")

	// TODO: add more proper client options
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	}

	conn, err := grpc.NewClient(url, opts...)
	if err != nil {
		return authServiceClient{}, fmt.Errorf("failed to create grpc client: %w", err)
	}

	asc := pb.NewAuthServiceClient(conn)

	return authServiceClient{
		conn: conn,
		asc:  asc,
	}, nil
}
