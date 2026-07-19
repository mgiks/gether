package errs

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidToken      = fmt.Errorf("invalid token")
	ErrExpiredToken      = fmt.Errorf("expired token")
	ErrTokenRoomMismatch = fmt.Errorf("token is not meant for this room")

	ErrInvalidCredentials = fmt.Errorf("invalid credentials")
)

var (
	ErrGrpcInvalidToken      = status.Errorf(codes.FailedPrecondition, "invalid token")
	ErrGrpcExpiredToken      = status.Errorf(codes.FailedPrecondition, "expired token")
	ErrGrpcTokenRoomMismatch = status.Errorf(codes.FailedPrecondition, "token is not meant for this room")

	ErrGrpcInvalidCredentials = status.Errorf(codes.FailedPrecondition, "invalid credentials")
)
