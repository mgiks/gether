package main

import (
	"io"
	"log"
	"net/http"
)

func handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")

	resp, err := http.Post(roomServiceURL+"/rooms", "application/json", r.Body)
	if err != nil {
		log.Printf("handleCreateRoom: failed creating request: %s\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("handleCreateRoom: failed reading room service response: %s\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	if _, err := w.Write(payload); err != nil {
		log.Printf("handleCreateRoom: failed to write a response: %s\n", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
