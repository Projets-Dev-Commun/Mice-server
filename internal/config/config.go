package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config stores all config variables for the server
type Config struct {
	Port   string
	DBHost string
	DBUser string
	DBPass string
	DBName string
	Env    string
}

// Load the config from the file .env
func Load() (*Config, error) {

	// if .env not found - exit
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf(".env file not found: %w", err)
	}
	godotenv.Load()

	// parse loaded values
	cfg := &Config{
		Port:   os.Getenv("PORT"),
		DBHost: os.Getenv("DB_HOST"),
		DBUser: os.Getenv("DB_USER"),
		DBPass: os.Getenv("DB_PASS"),
		DBName: os.Getenv("DB_NAME"),
		Env:    os.Getenv("ENV"),
	}

	// minimal validation
	if cfg.Port == "" {
		return nil, fmt.Errorf("PORT is required in .env file!")
	}

	return cfg, nil
}
