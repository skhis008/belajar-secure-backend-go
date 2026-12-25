package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"sentinel-api/internal/config"
	"sentinel-api/internal/handler"
	"sentinel-api/internal/middleware"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("gagal membaca file .env")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func (w http.ResponseWriter, r *http.Request)  {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "%s is healthy", cfg.AppName)
	})

	mux.HandleFunc("POST /api/users", handler.CreateUser)

	server := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.AppPort),
		Handler: middleware.RequestID(middleware.Logger(mux)),
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 60 * time.Second,
	}

	log.Printf("%s running on port %d", cfg.AppName, cfg.AppPort)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
