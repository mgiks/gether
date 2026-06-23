package main

import (
	"log"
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

	logger, err := logging.NewZapLogger(environment, "api_gateway")
	if err != nil {
		log.Fatalf("failed to initialize logger: %v\n", err)
	}

	logger.Info("starting service...")

	frontEndURL := env.GetString("FRONTEND_URL", "*")
	if environment != "development" && frontEndURL == "*" {
		log.Fatal("FRONTEND_URL environment variable not set")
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

	logger.Infow("service's http server has started listening", "port", port)
	logger.Fatalf("service's http server encountered an error: %v\n", http.ListenAndServe(port, mux))
}
