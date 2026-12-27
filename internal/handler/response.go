package handler

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Message string            `json:"message"`
	Erorrs  map[string]string `json:"errors,omitempty"`
}

func WriteError(w http.ResponseWriter, status int, message string, errors map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(ErrorResponse{
		Message: message,
		Erorrs:  errors,
	})
}
