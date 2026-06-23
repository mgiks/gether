package main

import (
	"net/http"

	c "github.com/go-chi/cors"
	"github.com/mgiks/gether/shared/env"
	"github.com/mgiks/gether/shared/logging"
)

const (
	port = ":8080"
)

func main() {
	environment := env.GetString("ENVIRONMENT", "development")

	logger, err := logging.NewZapLogger(environment, "api gateway")
	if err != nil {
		logger.Fatalw("failed to initialize logger", "err", err)
	}

	logger.Info("starting...")

	frontEndURL := env.GetString("FRONTEND_URL", "*")
	if environment != "development" && frontEndURL == "*" {
		logger.Fatalw("environment variable not set", "key", "FRONTEND_URL")
	}

	cors := c.New(c.Options{
		AllowedOrigins: []string{frontEndURL},
		AllowedMethods: []string{"HEAD", "GET", "POST"},
	})

	handler := newTransportHandler(logger)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", handler.handleCreateRoom)
	mux.HandleFunc("GET /ws/rooms/{roomID}", handler.handleRoomWebsocket)

	cors.Handler(mux)

	logger.Infow("http server has started listening", "port", port)
	logger.Fatalw("http server encountered an error", "err", http.ListenAndServe(port, mux))
}
