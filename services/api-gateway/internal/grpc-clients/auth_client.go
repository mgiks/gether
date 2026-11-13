package grpcclients

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/conn-closer"
	"github.com/mgiks/gether/shared/env"
	pb "github.com/mgiks/gether/shared/proto/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthServiceClient interface {
	conncloser.ConnCloser
	pb.AuthServiceClient
}

type authServiceClient struct {
	asc  pb.AuthServiceClient
	conn *grpc.ClientConn
}

func (c authServiceClient) CreateUser(ctx context.Context, in *pb.CreateUserRequest, opts ...grpc.CallOption) (*pb.CreateUserResponse, error) {
	return c.asc.CreateUser(ctx, in, opts...)
}

func (c authServiceClient) ConfirmUserEmail(ctx context.Context, in *pb.ConfirmUserEmailRequest, opts ...grpc.CallOption) (*pb.ConfirmUserEmailResponse, error) {
	return c.asc.ConfirmUserEmail(ctx, in, opts...)
}

func (c authServiceClient) ForgeGuestAccessToken(ctx context.Context, in *pb.ForgeGuestAccessTokenRequest, opts ...grpc.CallOption) (*pb.ForgeGuestAccessTokenResponse, error) {
	return c.asc.ForgeGuestAccessToken(ctx, in, opts...)
}

func (c authServiceClient) ForgeUserTokenPair(ctx context.Context, in *pb.ForgeUserTokenPairRequest, opts ...grpc.CallOption) (*pb.ForgeUserTokenPairResponse, error) {
	return c.asc.ForgeUserTokenPair(ctx, in, opts...)
}

func (c authServiceClient) RefreshUserAccessToken(ctx context.Context, in *pb.RefreshUserAccessTokenRequest, opts ...grpc.CallOption) (*pb.RefreshUserAccessTokenResponse, error) {
	return c.asc.RefreshUserAccessToken(ctx, in, opts...)
}

func (c authServiceClient) ValidateAccessToken(ctx context.Context, in *pb.ValidateAccessTokenRequest, opts ...grpc.CallOption) (*pb.ValidateAccessTokenResponse, error) {
	return c.asc.ValidateAccessToken(ctx, in, opts...)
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
