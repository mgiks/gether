package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/mgiks/gether/shared/proto/auth"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type userIdKeyType string

const userIdKey userIdKeyType = "userId"

func (h transportHandler) authMiddleware(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			h.writeUnauthorizedStatus(w, "missing 'Authorization' header")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			h.writeUnauthorizedStatus(w, "invalid 'Authorization' scheme")
			return
		}

		ctx := r.Context()

		token := parts[1]

		resp, err := h.authService.ValidateAccessToken(ctx, &auth.ValidateAccessTokenRequest{Token: token})
		if err != nil {
			s, ok := status.FromError(err)
			if !ok {
				h.internalServerError(w, r, fmt.Errorf("incorrect grpc error format"))
			}

			switch s.Code() {
			case codes.FailedPrecondition:
				h.writeUnauthorizedStatus(w, s.Message())
			default:
				h.internalServerError(w, r, fmt.Errorf("failed to validate access token: %w", err))
			}
			return
		}

		ctx = context.WithValue(ctx, userIdKey, resp.GetTokenSubject())
		handler.ServeHTTP(w, r.WithContext(ctx))
	}
}

func getUserIdFromContext(ctx context.Context) (string, error) {
	value, ok := ctx.Value(userIdKey).(string)
	if !ok {
		return "", fmt.Errorf("'%v' key can't be parsed as a string", userIdKey)
	}

	return value, nil
}

func (t transportHandler) writeUnauthorizedStatus(w http.ResponseWriter, msg string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	t.unauthorizedResponse(w, msg)
}
