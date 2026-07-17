package grpcserver

import (
	"context"
	"fmt"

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
	token, err := s.svc.ForgeGuestToken()
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("guest token forged")

	return &authPb.ForgeGuestTokenResponse{AccessToken: token}, nil
}

func (s authServiceServer) ForgeUserToken(ctx context.Context, r *authPb.ForgeUserTokenRequest) (*authPb.ForgeUserTokenResponse, error) {
	accessToken, refreshToken, refreshTokenExpiration, err := s.svc.ForgeUserToken(ctx, r.Email, r.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("user token forged")

	return &authPb.ForgeUserTokenResponse{AccessToken: accessToken, RefreshToken: refreshToken, RefreshTokenExpiration: refreshTokenExpiration}, nil
}

func (s authServiceServer) RefreshAccessToken(ctx context.Context, r *authPb.RefreshAccessTokenRequest) (*authPb.RefreshAccessTokenResponse, error) {
	accessToken, isValidToken, err := s.svc.RefreshAccessToken(ctx, r.RefreshToken)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("access token refreshed")

	return &authPb.RefreshAccessTokenResponse{AccessToken: accessToken, IsValidToken: isValidToken}, nil
}

func (s authServiceServer) ValidateAccessToken(ctx context.Context, r *authPb.ValidateAccessTokenRequest) (*authPb.ValidateAccessTokenResponse, error) {
	token, err := s.svc.ParseAccessToken(r.GetToken())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	valid, reason, err := s.svc.IsValidAccessToken(token)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	sub, err := token.Claims.GetSubject()
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to get subject from token: %v", err.Error()))
	}

	return &authPb.ValidateAccessTokenResponse{Valid: valid, Reason: reason, Sub: sub}, nil
}

func (s authServiceServer) ForgeRoomAccessToken(ctx context.Context, r *authPb.ForgeRoomAccessTokenRequest) (*authPb.ForgeRoomAccessTokenResponse, error) {
	token, err := s.svc.ForgeRoomAccessToken(r.GetRoomId(), r.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &authPb.ForgeRoomAccessTokenResponse{Token: token}, nil
}

func (s authServiceServer) ValidateRoomAccessToken(ctx context.Context, r *authPb.ValidateRoomAccessTokenRequest) (*authPb.ValidateRoomAccessTokenResponse, error) {
	token, err := s.svc.ParseRoomAccessToken(r.GetToken())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	valid, reason, err := s.svc.IsValidRoomAccessToken(token, r.GetRoomId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	sub, err := token.Claims.GetSubject()
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to get subject from token: %v", err.Error()))
	}

	return &authPb.ValidateRoomAccessTokenResponse{Valid: valid, Reason: reason, Sub: sub}, nil
}

func NewServer(svc service.Service, logger logging.Logger) (authServiceServer, error) {
	srv := authServiceServer{
		svc:    svc,
		logger: logger,
	}

	return srv, nil
}
