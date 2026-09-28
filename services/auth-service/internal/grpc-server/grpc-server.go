package grpcserver

import (
	"context"

	"github.com/mgiks/gether/services/auth-service/internal/service"
	"github.com/mgiks/gether/shared/errs"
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
	user, code, err := s.svc.CreateUser(ctx, r.GetUsername(), r.GetEmail(), r.GetPassword())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	s.logger.Infow("user created", "userId", user.Id)

	return &authPb.CreateUserResponse{User: user.ToProto(), EmailConfirmationCode: code}, nil
}

func (s authServiceServer) ConfirmUserEmail(ctx context.Context, r *authPb.ConfirmUserEmailRequest) (*authPb.ConfirmUserEmailResponse, error) {
	if err := s.svc.ConfirmUserEmail(ctx, r.GetUserId(), r.GetCode()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &authPb.ConfirmUserEmailResponse{}, nil
}

func (s authServiceServer) ForgeGuestAccessToken(ctx context.Context, r *authPb.ForgeGuestAccessTokenRequest) (*authPb.ForgeGuestAccessTokenResponse, error) {
	token, user, err := s.svc.ForgeGuestAccessToken()
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &authPb.ForgeGuestAccessTokenResponse{AccessToken: token.ToProto(), User: user.ToProto()}, nil
}

func (s authServiceServer) ForgeUserTokenPair(ctx context.Context, r *authPb.ForgeUserTokenPairRequest) (*authPb.ForgeUserTokenPairResponse, error) {
	accessToken, refreshToken, user, err := s.svc.ForgeUserTokenPair(ctx, r.Email, r.Password)
	if err != nil {
		switch err {
		case service.ErrInvalidCredentials:
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &authPb.ForgeUserTokenPairResponse{
		AccessToken:  accessToken.ToProto(),
		RefreshToken: refreshToken.ToProto(),
		User:         user.ToProto(),
	}, nil
}

func (s authServiceServer) RefreshUserAccessToken(ctx context.Context, r *authPb.RefreshUserAccessTokenRequest) (*authPb.RefreshUserAccessTokenResponse, error) {
	token, user, err := s.svc.RefreshUserAccessToken(ctx, r.RefreshToken)

	if err != nil {
		switch err {
		case errs.ErrInvalidToken, errs.ErrExpiredToken:
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &authPb.RefreshUserAccessTokenResponse{AccessToken: token.ToProto(), User: user.ToProto()}, nil
}

func (s authServiceServer) ValidateAccessToken(ctx context.Context, r *authPb.ValidateAccessTokenRequest) (*authPb.ValidateAccessTokenResponse, error) {
	subject, err := s.svc.ValidateAccessToken(r.Token)
	if err != nil {
		switch err {
		case errs.ErrInvalidToken, errs.ErrExpiredToken:
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &authPb.ValidateAccessTokenResponse{TokenSubject: subject}, nil
}

func NewServer(svc service.Service, logger logging.Logger) (authServiceServer, error) {
	srv := authServiceServer{
		svc:    svc,
		logger: logger,
	}

	return srv, nil
}
