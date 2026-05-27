package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	JWTSecret string
}

func Load() (*Config, error) {
	// Загружаем .env файл (если он есть)
	_ = godotenv.Load() // игнорируем ошибку, если файла нет

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-change-me"
	}

	return &Config{
		Port:      ":" + port,
		JWTSecret: jwtSecret,
	}, nil
}
