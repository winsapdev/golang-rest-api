package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort    string
	GinMode    string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func Load() (Config, error) {
	// File .env opsional; environment variable dari deployment tetap digunakan.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	appPort := envOrDefault("APP_PORT", "8080")
	if err := validatePort("APP_PORT", appPort); err != nil {
		return Config{}, err
	}

	dbPort := envOrDefault("DB_PORT", "3306")
	if err := validatePort("DB_PORT", dbPort); err != nil {
		return Config{}, err
	}

	ginMode := envOrDefault("GIN_MODE", "debug")
	switch ginMode {
	case "debug", "release", "test":
	default:
		return Config{}, fmt.Errorf("invalid GIN_MODE %q", ginMode)
	}

	dbHost, err := requiredEnv("DB_HOST")
	if err != nil {
		return Config{}, err
	}
	dbUser, err := requiredEnv("DB_USER")
	if err != nil {
		return Config{}, err
	}
	dbName, err := requiredEnv("DB_NAME")
	if err != nil {
		return Config{}, err
	}

	return Config{
		AppPort:    appPort,
		GinMode:    ginMode,
		DBHost:     dbHost,
		DBPort:     dbPort,
		DBUser:     dbUser,
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     dbName,
	}, nil
}

func requiredEnv(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("required environment variable %s is not set", key)
	}
	return value, nil
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func validatePort(key, value string) error {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535", key)
	}
	return nil
}
