package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type apiResponse struct {
	Data any `json:"data"`
}

type apiError struct {
	Error string `json:"error"`
}

func jsonResponse(w http.ResponseWriter, status int, data any) error {
	return writeJson(w, status, apiResponse{
		Data: data,
	})
}

func jsonError(w http.ResponseWriter, status int, msg string) error {
	return writeJson(w, status, apiError{
		Error: msg,
	})
}

func writeJson(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}

	if _, err := w.Write(payload); err != nil {
		return fmt.Errorf("failed to write data to the connection: %w", err)
	}

	return nil
}

func readJson(w http.ResponseWriter, r *http.Request, dst any) error {
	var maxBytes int64 = 1_048_576 // 1 MB

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read body: %w", err)
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("failed to unmarshal json: %w", err)
	}

	return nil
}
