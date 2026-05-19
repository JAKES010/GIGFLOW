package config

import (
	"os"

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
	// Try to read .env file (only in development)
	godotenv.Load()

	return &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "GigFlow"),
			Env:  getEnv("APP_ENV", "development"),
		},
		Server: ServerConfig{
			Port: getEnv("PORT", "3000"),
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
