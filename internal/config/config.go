package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	APIKey string
	Port   string
}

func NewConfig() (*Config, error) {
	// Load environment variables from .env file
	err := godotenv.Load("./.env")
	if err != nil {
		return nil, err
	}

	// Get environment variables
	apiKey := os.Getenv("API_KEY")
	port := os.Getenv("PORT")

	// Validate API key
	if apiKey == "" {
		return nil, errors.New("API_KEY is not set")
	}

	// Set the default port if not provided
	if port == "" {
		port = "8080"
	}

	return &Config{
		APIKey: apiKey,
		Port:   port,
	}, nil
}
