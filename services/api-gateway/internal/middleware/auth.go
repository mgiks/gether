package middleware

import (
	"context"
	"fmt"
	"net/http"

	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	"github.com/mgiks/gether/shared/proto/auth"
)

type middlewareProvider struct {
	logger ErrorLogger
}

type userIdKeyType string

const userIdKey userIdKeyType = "userId"

func (p middlewareProvider) AuthMiddleware(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authToken, err := r.Cookie("auth_token")
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if err := authToken.Valid(); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		authService, err := grpcclients.NewAuthServiceClient()
		if err != nil {
			p.logger.Errorw("failed to initialize auth service", "err", err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		defer authService.CloseConn()

		ctx := r.Context()

		resp, err := authService.ParseToken(ctx, &auth.ParseTokenRequest{Token: authToken.Value})
		if err != nil {
			p.logger.Errorw("failed to parse token", "err", err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		ctx = context.WithValue(ctx, userIdKey, resp.GetSub())
		h.ServeHTTP(w, r.WithContext(ctx))
	}
}

func GetUserIdFromContext(ctx context.Context) (string, error) {
	value, ok := ctx.Value(userIdKey).(string)
	if !ok {
		return "", fmt.Errorf("'%v' key can't be parsed as a string", userIdKey)
	}

	return value, nil
}

type ErrorLogger interface {
	Errorw(msg string, keysAndValues ...any)
}

func NewMiddlewareProvider(logger ErrorLogger) middlewareProvider {
	return middlewareProvider{
		logger: logger,
	}
}
