package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppName  string
	AppPort  string
	Database PostgresConfig
}

type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DB       string
	DSN      string
	SSLMode  string
}

func Load() *Config {
	return &Config{
		AppName: "subscription-service",
		AppPort: getEnv("APP_PORT", "8080"),
		Database: PostgresConfig{
			User:     getEnv("POSTGRES_USER", "subscription_user"),
			Password: getEnv("POSTGRES_PASSWORD", "subscription_pass"),
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			DB:       getEnv("POSTGRES_DB", "subscription_service"),
			DSN:      getEnv("DATABASE_URL", ""),
			SSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),
		},
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultVal
}
