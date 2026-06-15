package main

import (
	"log"
	"net/http"

	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/services/room-service/internal/store"
)

const port = ":8081"

func main() {
	log.Println("starting Room Service...")

	storage := store.NewInMemStore()

	svc := service.NewService(storage)

	http.HandleFunc("POST /rooms", newCreateRoomHandler(svc))
	http.HandleFunc("GET /rooms/{roomID}", newGetRoomHandler(svc))

	log.Printf("Room service listening on %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
