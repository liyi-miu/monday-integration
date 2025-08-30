package main

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	DBConnStr          string
	MondayClientID     string
	MondayClientSecret string
	ServerAddress      string
}

// LoadConfig loads configuration from a .env file or environment variables.
func LoadConfig() (*Config, error) {
	// Load .env file if it exists. Useful for local development.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables.")
	}

	return &Config{
		DBConnStr:          getEnv("DB_CONNECTION_STRING", "postgres://postgres:postgres@localhost:5432/liyihwi?sslmode=disable"),
		MondayClientID:     getEnv("MONDAY_CLIENT_ID", "493d0b507bb8e06a7abd74dd5650cbbf"),
		MondayClientSecret: getEnv("MONDAY_CLIENT_SECRET", "896a77c73da92fee680d7fe6a2c8b3be"),
		ServerAddress:      getEnv("SERVER_ADDRESS", ":5080"),
	}, nil
}

// Helper to read an env var or return a default.
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
