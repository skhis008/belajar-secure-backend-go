package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"sentinel-api/internal/service"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "JSON tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.service.CreateUser(ctx, req.Name, req.Email)

	if err != nil {
		if errors.Is(err, service.ErrInvalidUser) {
			WriteError(w, http.StatusBadRequest, "Data penggunak tidak valid", nil)
			return
		}

		if errors.Is(err, service.ErrEmailExists) {
			WriteError(w, http.StatusConflict, "Email sudah digunakan", nil)
			return
		}

		WriteError(w, http.StatusInternalServerError, "Terjadi kesalahan server", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id < 1 {
		WriteError(w, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.service.GetUserByID(ctx, id)

	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			WriteError(w, http.StatusNotFound, "Pengguna tidak ditemukan", nil)
			return
		}

		WriteError(w, http.StatusInternalServerError, "Terjadi kesalahan server", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
