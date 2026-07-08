// Package config carrega a configuração da aplicação a partir de variáveis de ambiente.
package config

import (
	"os"
	"strings"
)

type Config struct {
	Env                string // dev | prod
	Port               string
	DatabaseURL        string
	JWTSecret          string
	CORSAllowedOrigins []string
	AutoMigrate        bool
}

func Load() *Config {
	return &Config{
		Env:                getEnv("ENV", "dev"),
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://app:app@localhost:5432/app?sslmode=disable"),
		JWTSecret:          getEnv("JWT_SECRET", "dev-secret-change-me"),
		CORSAllowedOrigins: strings.Split(getEnv("CORS_ALLOWED_ORIGINS", "*"), ","),
		AutoMigrate:        getEnv("AUTO_MIGRATE", "true") == "true",
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
