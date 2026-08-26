package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type apiResponse struct {
	Data json.RawMessage `json:"data"`
}

type apiError struct {
	Error any `json:"error"`
}

func jsonResponse(w http.ResponseWriter, status int, data any) error {
	var (
		payload []byte
		err     error
	)

	msg, ok := data.(proto.Message)
	if ok {
		m := protojson.MarshalOptions{EmitUnpopulated: true, EmitDefaultValues: true}
		payload, err = m.Marshal(msg)
	} else {
		payload, err = json.Marshal(data)
	}

	if err != nil {
		return fmt.Errorf("failed to marshal json")
	}

	return writeJson(w, status, apiResponse{
		Data: payload,
	})
}

func jsonError(w http.ResponseWriter, status int, msg any) error {
	return writeJson(w, status, apiError{
		Error: msg,
	})
}

func writeJson(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data")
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
