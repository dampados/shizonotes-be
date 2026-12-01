package config

import (
	"os"
	"path/filepath"
	"shizonotes-be/internal/apperrors"

	"github.com/joho/godotenv"
)

type Config struct {
	// DB_DSN     string
	// JWT_SECRET string
	Address string
	// LogLevel   string
}

func Load() (*Config, error) {
	cfgPath := filepath.Join(".", ".env")
	if err := godotenv.Load(cfgPath); err != nil {
		return nil, apperrors.ErrConfigFileNotFound
	}

	address := os.Getenv("ADDRESS")
	// if _, err := strconv.Atoi(appPort); err != nil {
	if address == "" {
		address = ":9999"
	}

	return &Config{
		Address: address,
		// DB_DSN:     os.Getenv("DB_DSN"),
		// JWT_SECRET: os.Getenv("JWT_SECRET"),
	}, nil
}
