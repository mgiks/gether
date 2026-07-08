package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/proto/auth"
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

		token := parts[1]

		authService, err := grpcclients.NewAuthServiceClient()
		if err != nil {
			h.internalServerError(w, r, fmt.Errorf("failed to initialize auth service: %w", err))
			return
		}
		defer authService.CloseConn()

		ctx := r.Context()

		resp, err := authService.ValidateToken(ctx, &auth.ValidateTokenRequest{Token: token})
		if err != nil {
			h.internalServerError(w, r, fmt.Errorf("failed to parse token: %w", err))
			return
		}

		if !resp.GetValid() {
			h.writeUnauthorizedStatus(w, "invalid 'Authorization' scheme")
			return
		}

		ctx = context.WithValue(ctx, userIdKey, resp.GetSub())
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
