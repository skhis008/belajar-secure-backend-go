package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppName string
	AppPort int
	AppEnv  string
}

func Load() (*Config, error) {
	appName := os.Getenv("APP_NAME")
	appPort := os.Getenv("APP_PORT")
	appEnv := os.Getenv("APP_ENV")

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

	return &Config{
		AppName: appName,
		AppPort: port,
		AppEnv: appEnv,
	}, nil
}
