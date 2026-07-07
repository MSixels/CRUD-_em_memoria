package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// errorResponse is the standard JSON shape for every error: {"error": "..."}.
type errorResponse struct {
	Error string `json:"error"`
}

// writeJSON serializes v as JSON with the given status and the JSON content type.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to encode JSON response", "error", err)
	}
}

// writeError writes a JSON error envelope with the given status and message.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
