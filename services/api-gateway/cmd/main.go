package main

import (
	"net/http"

	c "github.com/go-chi/cors"
	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	wsmanager "github.com/mgiks/gether/services/api-gateway/internal/ws-manager"
	"github.com/mgiks/gether/shared/env"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
)

var port = env.GetString("GATEWAY_HTTP_ADDR", ":8080")

func main() {
	debugMode := env.GetBool("DEBUG", false)

	logger, err := logging.NewZapLogger("api gateway", debugMode)
	if err != nil {
		logger.Fatalw("failed to initialize logger", "err", err)
	}

	logger.Info("starting...")

	environment := env.GetString("ENVIRONMENT", "development")

	frontEndOrigin := env.GetString("FRONTEND_ORIGIN", "http://127.0.0.1:5173")
	if environment != "development" && frontEndOrigin == "http://127.0.0.1:5173" {
		logger.Fatalw("environment variable not set", "key", "FRONTEND_ORIGIN")
	}

	logger.Info("connecting to rabbitMq...")
	rmq, err := messaging.NewRabbitMq(logger, 5)
	if err != nil {
		logger.Fatalw("failed to connect to rabbitMq", "err", err)
	}
	defer rmq.CloseConn()
	logger.Info("successfully connected to rabbitMq")

	logger.Info("connecting to room service...")
	roomService, err := grpcclients.NewRoomServiceClient()
	if err != nil {
		logger.Fatalw("failed to connect to room service", "err", err)
	}
	defer roomService.CloseConn()
	logger.Info("successfully connected to room service")

	logger.Info("connecting to auth service...")
	authService, err := grpcclients.NewAuthServiceClient()
	if err != nil {
		logger.Fatalw("failed to connect to room service", "err", err)
	}
	defer authService.CloseConn()
	logger.Info("successfully connected to auth service")

	logger.Info("connecting to auth service...")
	ytService, err := grpcclients.NewYtServiceClient()
	if err != nil {
		logger.Fatalw("failed to connect to yt service", "err", err)
	}
	defer ytService.CloseConn()
	logger.Info("successfully connected to yt service")

	wsMngr := wsmanager.NewWsManager()
	transportHandler := newTransportHandler(roomService, authService, ytService, wsMngr, rmq, logger)

	handleRoomWebsocket, err := transportHandler.newRoomWebsocketHandler()
	if err != nil {
		logger.Fatalw("failed to create room websocket handler", "err", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", transportHandler.authMiddleware(transportHandler.handleCreateRoom))
	mux.HandleFunc("POST /api/rooms/{roomId}/entry-tokens", transportHandler.authMiddleware(transportHandler.handleCreateRoomEntryToken))
	mux.HandleFunc("POST /api/rooms/{roomId}/chat-messages", transportHandler.authMiddleware(transportHandler.handleCreateChatMessage))

	mux.HandleFunc("POST /api/auth/signup", transportHandler.handleSignUpUser)
	mux.HandleFunc("POST /api/auth/login", transportHandler.handleLogInUser)

	mux.HandleFunc("POST /api/tokens/guest-token", transportHandler.handleCreateGuestToken)
	mux.HandleFunc("POST /api/tokens/refresh", transportHandler.handleRefreshAcessToken)

	mux.HandleFunc("GET /api/yt/search/suggestions", transportHandler.handleGetYtSearchSuggestions)
	mux.HandleFunc("GET /api/yt/search/results", transportHandler.handleGetYtSearchResults)

	mux.HandleFunc("POST /api/users/confirm-email", transportHandler.handleConfirmEmail)

	mux.HandleFunc("GET /ws/rooms/{roomId}", handleRoomWebsocket)

	cors := c.New(c.Options{
		AllowedOrigins:   []string{frontEndOrigin},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	})

	handler := cors.Handler(mux)

	logger.Infow("http server has started listening", "port", port)
	logger.Fatalw("http server encountered an error", "err", http.ListenAndServe(port, handler))
}
