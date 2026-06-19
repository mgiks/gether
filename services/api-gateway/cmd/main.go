package main

import (
	"log"
	"net/http"

	c "github.com/go-chi/cors"
	"github.com/mgiks/gether/shared/env"
)

const (
	port           = ":8080"
	roomServiceURL = "http://localhost:8081"
)

func main() {
	log.Println("starting API Gateway...")

	environment := env.GetString("ENVIRONMENT", "development")

	acm := newActiveRoomManager()

	frontEndURL := env.GetString("FRONTEND_URL", "*")
	if environment != "development" && frontEndURL == "*" {
		log.Fatal("FRONTEND_URL environment variable not set")
	}

	cors := c.New(c.Options{
		AllowedOrigins: []string{frontEndURL},
		AllowedMethods: []string{"HEAD", "GET", "POST"},
	})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", handleCreateRoom)
	mux.HandleFunc("GET /ws/rooms/{roomID}", func(w http.ResponseWriter, r *http.Request) {
		handleRoomWebsocket(acm, w, r)
	})

	cors.Handler(mux)

	log.Printf("API Gateway listening on %s", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
