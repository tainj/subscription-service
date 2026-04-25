package repository

import (
	"context"
	"log/slog"

	"github.com/tainj/subscription-service/internal/db"
	"github.com/tainj/subscription-service/internal/domain"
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

func (r *SubscriptionsRepository) CreateSubscription(ctx context.Context, subscription *domain.Subscription) (string, error) {
	query := `INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var subscriptionID string
	err := r.db.Db.QueryRowContext(ctx, query, subscription.ServiceName, subscription.Price, subscription.UserID, subscription.StartDate, subscription.EndDate).Scan(&subscriptionID)
	if err != nil {
		r.logger.Error("failed to insert subscription", "error", err)
		return "", err
	}
	return subscriptionID, nil
}