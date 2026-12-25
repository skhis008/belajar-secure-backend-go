package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strings"
)

type CreateUserRequest struct {
	Name string `json:"name"`
	Email string `json:"email"`
}

func validateCreateUser (req CreateUserRequest) map[string]string {
	errors := make(map[string]string)

	if strings.TrimSpace(req.Name) == "" {
		errors["name"] = "Nama wajib di isi"
	}

	if strings.TrimSpace(req.Email) == "" {
		errors["email"] = "Email wajib diisi"
	} else {
		_, err := mail.ParseAddress(req.Email)

		if err != nil {
			errors["email"] = "Format email tidak valid"
		}
	}

	return errors
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateUserRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&req)
	if err != nil {
		var maxBytesError *http.MaxBytesError

		if errors.As(err, &maxBytesError) {
			WriteError(w, http.StatusRequestEntityTooLarge, "Ukuran request terlalu besat", nil)
			return
		}

		WriteError(w, http.StatusBadRequest, "Format json tidak valid", nil)
		return
	}

	err = decoder.Decode(&struct{}{})
	if err != io.EOF {
		WriteError(w, http.StatusBadRequest, "Request hanya boleh satu objek json", nil)
		return
	}

	validationErrors := validateCreateUser(req)

	if len(validationErrors) > 0 {
		WriteError(w, http.StatusBadRequest, "Validasi gagal", validationErrors)
		return
	}

	w.Header().Set("Content-Type", "applicaton/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "user berhasil dibuat",
		"name": req.Name,
		"email": req.Email,
	})
}
