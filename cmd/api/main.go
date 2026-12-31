package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"sentinel-api/internal/cache"
	"sentinel-api/internal/config"
	"sentinel-api/internal/database"
	"sentinel-api/internal/handler"
	"sentinel-api/internal/middleware"
	"sentinel-api/internal/repository"
	"sentinel-api/internal/service"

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

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("Database berhasil terhubung")

	database.LogDatabaseStats(db)

	redisClient, err := cache.Connect(cfg)
	if err != nil {
		db.Close()
		log.Fatal(err)
	}
	defer redisClient.Close()

	log.Println("Redis berhasil terhubung")

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, redisClient)
	userHandler := handler.NewUserHandler(userService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "%s is healthy", cfg.AppName)
	})

	mux.HandleFunc("POST /api/users", userHandler.CreateUser)
	mux.HandleFunc("GET /api/users/{id}", userHandler.GetUserByID)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.AppPort),
		Handler:      middleware.RequestID(middleware.Logger(mux)),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("%s running on port %d", cfg.AppName, cfg.AppPort)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
