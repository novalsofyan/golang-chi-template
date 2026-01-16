// Package jsonresponder for JSON responder
package jsonresponder

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type JSONResponder interface {
	Respond(w http.ResponseWriter, status int, data any)
}

type Responder struct {
	logger *slog.Logger
}

func NewResponder(logger *slog.Logger) JSONResponder {
	return &Responder{logger: logger}
}

func (r *Responder) Respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")

	resp := map[string]any{
		"status": status,
		"data":   data,
	}

	w.WriteHeader(status)

	json.NewEncoder(w).Encode(resp)
}
