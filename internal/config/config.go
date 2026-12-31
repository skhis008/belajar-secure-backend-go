package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppName string
	AppPort int
	AppEnv  string

	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	DBMaxOpenConns int
	DBMaxIdleConns int
	DBConnMaxLifetime time.Duration

	RedisAddr string
	RedisPassword string
	RedisDB int
}

func Load() (*Config, error) {
	appName := os.Getenv("APP_NAME")
	appPort := os.Getenv("APP_PORT")
	appEnv := os.Getenv("APP_ENV")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")
	maxOpenConns := 25
	maxIdleConns := 10
	connMaxLifetime := 5 * time.Minute
	redisAddr := os.Getenv("REDIS_ADDR")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB := os.Getenv("REDIS_DB")

	if appName == "" {
		return nil, fmt.Errorf("APP_NAME wajib diisi")
	}

	if appPort == "" {
		return nil, fmt.Errorf("APP_PORT wajib diisi")
	}

	port, err := strconv.Atoi(appPort)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("APP_PORT harus berupa angka antara 1 sampai 65535")
	}

	if appEnv == "" {
		return nil, fmt.Errorf("APP_ENV wajib diisi")
	}

	databasePort, err := strconv.Atoi(dbPort)

	if err != nil || databasePort < 1 || databasePort > 65535 {
		return nil, fmt.Errorf("DB_PORT tidak valid")
	}

	if dbHost == "" {
		return nil, fmt.Errorf("DB_HOST harus di isi")
	}

	if dbName == "" {
		return nil, fmt.Errorf("DB_NAME tidak boleh kosong")
	}

	if dbPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD tidak boleh kosong")
	}

	if dbUser == "" {
		return nil, fmt.Errorf("DB_USER tidak boleh kosong")
	}

	if dbSSLMode == "" {
		return nil, fmt.Errorf("DB_SSLMODE tidak boleh kosong")
	}

	if redisAddr == "" {
		return nil, fmt.Errorf("REDIS_ADDR wajib di isi")
	}

	redisDBNumber, err := strconv.Atoi(redisDB)

	if err != nil || redisDBNumber < 0 {
		return nil, fmt.Errorf("REDIS_DB harus berupa angka nol atau lebih")
	}

	return &Config{
		AppName: appName,
		AppPort: port,
		AppEnv:  appEnv,

		DBHost:     dbHost,
		DBName:     dbName,
		DBPort:     databasePort,
		DBUser:     dbUser,
		DBPassword: dbPassword,
		DBSSLMode:  dbSSLMode,

		DBMaxOpenConns: maxOpenConns,
		DBMaxIdleConns: maxIdleConns,
		DBConnMaxLifetime: connMaxLifetime,

		RedisAddr: redisAddr,
		RedisPassword: redisPassword,
		RedisDB: redisDBNumber,
	}, nil
}
