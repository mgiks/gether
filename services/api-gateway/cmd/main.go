package main

import (
	"log"
	"net/http"
)

const (
	port           = ":8080"
	roomServiceURL = "http://localhost:8081"
)

func main() {
	log.Println("starting API Gateway...")

	acm := newActiveRoomManager()

	http.HandleFunc("POST /api/rooms", handleCreateRoom)
	http.HandleFunc("GET /ws/rooms/{roomID}", func(w http.ResponseWriter, r *http.Request) {
		handleRoomWebsocket(acm, w, r)
	})

	log.Printf("API Gateway listening on %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
