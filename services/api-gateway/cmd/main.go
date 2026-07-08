package main

import (
	"net/http"

	c "github.com/go-chi/cors"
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
	rmq, err := messaging.NewRabbitMq()
	if err != nil {
		logger.Fatalw("failed to connect to rabbitMq", "err", err)
	}
	logger.Info("successfully connected to rabbitMq")

	wsMngr := wsmanager.NewWsManager()
	transportHandler := newTransportHandler(logger, wsMngr, rmq)

	handleRoomWebsocket, err := transportHandler.newRoomWebsocketHandler()
	if err != nil {
		logger.Fatalw("failed to create room websocket handler", "err", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", transportHandler.authMiddleware(transportHandler.handleCreateRoom))
	mux.HandleFunc("POST /api/auth/register", transportHandler.handleRegisterUser)
	mux.HandleFunc("GET /api/auth/guest-token", transportHandler.handleGetGuestToken)
	mux.HandleFunc("GET /ws/rooms/{roomId}", transportHandler.authMiddleware(handleRoomWebsocket))

	cors := c.New(c.Options{
		AllowedOrigins:   []string{frontEndOrigin},
		AllowedHeaders:   []string{"Authorization"},
		AllowCredentials: true,
	})

	handler := cors.Handler(mux)

	logger.Infow("http server has started listening", "port", port)
	logger.Fatalw("http server encountered an error", "err", http.ListenAndServe(port, handler))
}
