package main

import (
	"log"
	"net/http"
)

const port = ":8080"

func main() {
	log.Println("starting API Gateway...")

	http.HandleFunc("POST /api/rooms", handleCreateRoom)
	log.Printf("API Gateway listening on %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
