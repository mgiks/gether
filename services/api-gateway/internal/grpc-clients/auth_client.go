package grpcclients

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/env"
	pb "github.com/mgiks/gether/shared/proto/auth"
	"github.com/mgiks/gether/shared/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthServiceClient interface {
	types.ConnCloser
	pb.AuthServiceClient
}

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

func (c authServiceClient) ForgeUserToken(ctx context.Context, in *pb.ForgeUserTokenRequest, opts ...grpc.CallOption) (*pb.ForgeUserTokenResponse, error) {
	return c.asc.ForgeUserToken(ctx, in, opts...)
}

func (c authServiceClient) RefreshAccessToken(ctx context.Context, in *pb.RefreshAccessTokenRequest, opts ...grpc.CallOption) (*pb.RefreshAccessTokenResponse, error) {
	return c.asc.RefreshAccessToken(ctx, in, opts...)
}

func (c authServiceClient) ValidateAccessToken(ctx context.Context, in *pb.ValidateAccessTokenRequest, opts ...grpc.CallOption) (*pb.ValidateAccessTokenResponse, error) {
	return c.asc.ValidateAccessToken(ctx, in, opts...)
}

func (c authServiceClient) ForgeRoomAccessToken(ctx context.Context, in *pb.ForgeRoomAccessTokenRequest, opts ...grpc.CallOption) (*pb.ForgeRoomAccessTokenResponse, error) {
	return c.asc.ForgeRoomAccessToken(ctx, in, opts...)
}

func (c authServiceClient) ValidateRoomAccessToken(ctx context.Context, in *pb.ValidateRoomAccessTokenRequest, opts ...grpc.CallOption) (*pb.ValidateRoomAccessTokenResponse, error) {
	return c.asc.ValidateRoomAccessToken(ctx, in, opts...)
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
