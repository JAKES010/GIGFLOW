package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all settings for our app
type Config struct {
	App    AppConfig
	Server ServerConfig
}

// AppConfig contains name and environment
type AppConfig struct {
	Name string
	Env  string
}

// ServerConfig contains port number
type ServerConfig struct {
	Port string
}

// Load reads settings from .env file or system
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load environment file: %w", err)
	}

	port := getEnv("PORT", "3000")
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, fmt.Errorf("PORT must be a number between 1 and 65535")
	}

	return &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "GigFlow"),
			Env:  getEnv("APP_ENV", "development"),
		},
		Server: ServerConfig{
			Port: port,
		},
	}, nil
}

// Helper function: get value from environment or use default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
