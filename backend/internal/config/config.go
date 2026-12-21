package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server       ServerConfig
	Database     DatabaseConfig
	JWT          JWTConfig
	CORS         CORSConfig
	Registration RegistrationConfig
}

type ServerConfig struct {
	Port    string
	GinMode string
}

type DatabaseConfig struct {
	Host        string
	Port        string
	User        string
	Password    string
	DBName      string
	SSLMode     string
	DatabaseURL string
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

type CORSConfig struct {
	Origins string
}

type RegistrationConfig struct {
	Open bool
}

var insecureDefaults = map[string]string{
	"JWT_SECRET":  "default-secret-change-me",
	"DB_PASSWORD": "postgres",
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	ginMode := getEnv("GIN_MODE", "debug")

	if ginMode == "release" {
		for envKey, insecure := range insecureDefaults {
			v := os.Getenv(envKey)
			if v == "" || v == insecure {
				return nil, fmt.Errorf("FATAL: %s must be set to a secure value in production (GIN_MODE=release)", envKey)
			}
		}
		if os.Getenv("CORS_ORIGINS") == "" {
			return nil, fmt.Errorf("FATAL: CORS_ORIGINS must be set in production (GIN_MODE=release)")
		}
	}

	accessExpiry, err := time.ParseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m"))
	if err != nil {
		accessExpiry = 15 * time.Minute
	}

	refreshExpiry, err := time.ParseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h"))
	if err != nil {
		refreshExpiry = 168 * time.Hour
	}

	regOpen := true
	if v := os.Getenv("REGISTRATION_OPEN"); v != "" {
		regOpen = strings.EqualFold(v, "true") || v == "1"
	}

	return &Config{
		Server: ServerConfig{
			Port:    getEnv("PORT", "8080"),
			GinMode: ginMode,
		},
		Database: DatabaseConfig{
			Host:        getEnv("DB_HOST", "localhost"),
			Port:        getEnv("DB_PORT", "5432"),
			User:        getEnv("DB_USER", "postgres"),
			Password:    getEnv("DB_PASSWORD", "postgres"),
			DBName:      getEnv("DB_NAME", "taskmanager"),
			SSLMode:     getEnv("DB_SSLMODE", "disable"),
			DatabaseURL: os.Getenv("DATABASE_URL"),
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", "default-secret-change-me"),
			AccessExpiry:  accessExpiry,
			RefreshExpiry: refreshExpiry,
		},
		CORS: CORSConfig{
			Origins: getEnv("CORS_ORIGINS", "http://localhost:5173"),
		},
		Registration: RegistrationConfig{
			Open: regOpen,
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
