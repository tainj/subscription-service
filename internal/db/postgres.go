package db

import (
	"context"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Config struct {
	UserName string `env:"POSTGRES_USER" env-default:"root"`
	Password string `env:"POSTGRES_PASSWORD" env-default:"123"`
	Host     string `env:"POSTGRES_HOST" env-default:"localhost"`
	Port     string `env:"POSTGRES_PORT" env-default:"5432"`
	DbName   string `env:"POSTGRES_DB" env-default:"yandex"`
	SSLMode  string `env:"POSTGRES_SSLMODE" env-default:"disable"`
	Dsn      string `env:"DATABASE_URL" env-default:""`
}

type DB struct {
	Db *sqlx.DB
}

func New(config Config) (*DB, error) {
	dsn := buildDSN(config)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}
	if _, err := db.Conn(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return &DB{Db: db}, nil
}

func buildDSN(config Config) string {
	sslMode := config.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}

	if config.Dsn != "" {
		if strings.Contains(config.Dsn, "sslmode=") {
			return config.Dsn
		}
		if strings.Contains(config.Dsn, "?") {
			return config.Dsn + "&sslmode=" + sslMode
		}
		return config.Dsn + "?sslmode=" + sslMode
	}

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Host,
		config.Port,
		config.UserName,
		config.Password,
		config.DbName,
		sslMode,
	)
}
