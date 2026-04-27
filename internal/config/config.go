package config

import (
	"os"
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
	cfg := &Config{
		AppName: "subscription-service",
		AppPort: "8080",
		Database: PostgresConfig{
			User:     "subscription_user",
			Password: "subscription_pass",
			Host:     "localhost",
			Port:     "5432",
			DB:       "subscription_service",
			DSN:      "",
			SSLMode:  "disable",
		},
	}

	applyEnvOverrides(cfg)

	return cfg
}

func applyEnvOverrides(cfg *Config) {
	cfg.AppName = getEnv("APP_NAME", cfg.AppName)
	cfg.AppPort = getEnv("APP_PORT", cfg.AppPort)

	cfg.Database.User = getEnv("POSTGRES_USER", cfg.Database.User)
	cfg.Database.Password = getEnv("POSTGRES_PASSWORD", cfg.Database.Password)
	cfg.Database.Host = getEnv("POSTGRES_HOST", cfg.Database.Host)
	cfg.Database.Port = getEnv("POSTGRES_PORT", cfg.Database.Port)
	cfg.Database.DB = getEnv("POSTGRES_DB", cfg.Database.DB)
	cfg.Database.DSN = getEnv("DATABASE_URL", cfg.Database.DSN)
	cfg.Database.SSLMode = getEnv("POSTGRES_SSLMODE", cfg.Database.SSLMode)
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}
