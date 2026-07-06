package grpcserver

import (
	"context"

	"github.com/mgiks/gether/services/auth-service/internal/service"
	"github.com/mgiks/gether/shared/logging"
	authPb "github.com/mgiks/gether/shared/proto/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServiceServer interface {
	authPb.UnimplementedAuthServiceServer
}

type authServiceServer struct {
	authPb.UnimplementedAuthServiceServer
	svc    service.Service
	logger logging.Logger
}

func (s authServiceServer) CreateUser(ctx context.Context, r *authPb.CreateUserRequest) (*authPb.CreateUserResponse, error) {
	user, err := s.svc.CreateUser(ctx, r.GetUsername(), r.GetEmail(), r.GetPassword())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("user created", "userId", user.Id)

	return &authPb.CreateUserResponse{User: user.ToProto()}, nil
}

func (s authServiceServer) ForgeGuestToken(ctx context.Context, r *authPb.ForgeGuestTokenRequest) (*authPb.ForgeGuestTokenResponse, error) {
	token, err := s.svc.ForgeGuestToken(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("guest token forged")

	return &authPb.ForgeGuestTokenResponse{Token: token}, nil
}

func NewServer(svc service.Service, logger logging.Logger) (authServiceServer, error) {
	srv := authServiceServer{
		svc:    svc,
		logger: logger,
	}

	return srv, nil
}
