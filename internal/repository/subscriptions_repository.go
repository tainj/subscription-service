package repository

import (
	// "context"
	// "github.com/tainj/subscription-service/internal/domain"
	"log/slog"
	"github.com/tainj/subscription-service/internal/db"
)

type SubscriptionsRepository struct {
	db *db.DB
	logger *slog.Logger
}

func NewSubscriptionsRepository(db *db.DB, logger *slog.Logger) *SubscriptionsRepository {
	return &SubscriptionsRepository{
		db: db,
		logger: logger.With(slog.String("layer", "repository")),
	}
}
