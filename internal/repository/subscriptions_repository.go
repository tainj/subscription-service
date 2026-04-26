package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tainj/subscription-service/internal/db"
	"github.com/tainj/subscription-service/internal/domain"
)

type SubscriptionsRepository struct {
	db     *db.DB
	logger *slog.Logger
}

func NewSubscriptionsRepository(db *db.DB, logger *slog.Logger) *SubscriptionsRepository {
	return &SubscriptionsRepository{
		db:     db,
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

func (r *SubscriptionsRepository) ListSubscriptions(ctx context.Context, filter *domain.ListSubscriptionsFilter) ([]*domain.Subscription, int, error) {
	var args []interface{}
	argIndex := 1

	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at FROM subscriptions WHERE 1=1`

	if filter.UserID != "" {
		query += ` AND user_id = $` + fmt.Sprint(argIndex)
		args = append(args, filter.UserID)
		argIndex++
	}
	if filter.ServiceName != "" {
		query += ` AND service_name ILIKE $` + fmt.Sprint(argIndex)
		args = append(args, "%"+filter.ServiceName+"%")
		argIndex++
	}
	if filter.StartFrom != "" {
		query += ` AND start_date >= $` + fmt.Sprint(argIndex)
		args = append(args, filter.StartFrom)
		argIndex++
	}
	if filter.StartTo != "" {
		query += ` AND start_date <= $` + fmt.Sprint(argIndex)
		args = append(args, filter.StartTo)
		argIndex++
	}

	// Count total before limit/offset
	countQuery := strings.ReplaceAll(query, "SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at", "SELECT COUNT(*)")
	var total int
	err := r.db.Db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		r.logger.Error("failed to count subscriptions", "error", err)
		return nil, 0, err
	}

	// Add pagination
	query += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Error("failed to query subscriptions", "error", err)
		return nil, 0, err
	}
	defer rows.Close()

	var subscriptions []*domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt)
		if err != nil {
			r.logger.Error("failed to scan subscription", "error", err)
			return nil, 0, err
		}
		subscriptions = append(subscriptions, &sub)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("error iterating subscriptions", "error", err)
		return nil, 0, err
	}

	return subscriptions, total, nil
}

func (r *SubscriptionsRepository) GetSubscriptionsSummary(ctx context.Context, filter *domain.SubscriptionsSummaryFilter) (*domain.SubscriptionsSummary, error) {
	var args []interface{}
	argIndex := 3

	query := `
		WITH filtered AS (
			SELECT
				price,
				GREATEST(
					date_trunc('month', start_date)::date,
					date_trunc('month', $1::date)::date
				) AS overlap_start,
				LEAST(
					date_trunc('month', COALESCE(end_date, $2::date))::date,
					date_trunc('month', $2::date)::date
				) AS overlap_end
			FROM subscriptions
			WHERE start_date <= $2
			  AND (end_date IS NULL OR end_date >= $1)
	`
	args = append(args, filter.From, filter.To)

	if filter.UserID != "" {
		query += ` AND user_id = $` + fmt.Sprint(argIndex)
		args = append(args, filter.UserID)
		argIndex++
	}

	if filter.ServiceName != "" {
		query += ` AND service_name ILIKE $` + fmt.Sprint(argIndex)
		args = append(args, "%"+filter.ServiceName+"%")
		argIndex++
	}

	query += `
		)
		SELECT COALESCE(SUM(
			(
				EXTRACT(YEAR FROM age(overlap_end, overlap_start)) * 12 +
				EXTRACT(MONTH FROM age(overlap_end, overlap_start)) + 1
			)::int * price
		), 0)
		FROM filtered
		WHERE overlap_start <= overlap_end
	`

	var total int
	err := r.db.Db.QueryRowContext(ctx, query, args...).Scan(&total)
	if err != nil {
		r.logger.Error("failed to calculate subscriptions summary", "error", err)
		return nil, err
	}

	return &domain.SubscriptionsSummary{Total: total}, nil
}

func (r *SubscriptionsRepository) GetSubscription(ctx context.Context, id string) (*domain.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at FROM subscriptions WHERE id = $1`
	var sub domain.Subscription
	err := r.db.Db.QueryRowContext(ctx, query, id).Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt)
	if err != nil {
		r.logger.Error("failed to get subscription by id", "error", err)
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &sub, nil
}

func (r *SubscriptionsRepository) UpdateSubscription(ctx context.Context, subscription *domain.Subscription) (*domain.Subscription, error) {
	query := `UPDATE subscriptions SET service_name = $1, price = $2, start_date = $3, end_date = $4, updated_at = NOW() WHERE id = $5 RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`
	var updatedSubscription domain.Subscription
	err := r.db.Db.QueryRowContext(ctx, query, subscription.ServiceName, subscription.Price, subscription.StartDate, subscription.EndDate, subscription.ID).Scan(&updatedSubscription.ID, &updatedSubscription.ServiceName, &updatedSubscription.Price, &updatedSubscription.UserID, &updatedSubscription.StartDate, &updatedSubscription.EndDate, &updatedSubscription.CreatedAt, &updatedSubscription.UpdatedAt)
	if err != nil {
		r.logger.Error("failed to update subscription", "error", err)
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &updatedSubscription, nil
}

func (r *SubscriptionsRepository) DeleteSubscription(ctx context.Context, id string) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	result, err := r.db.Db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Error("failed to delete subscription", "error", err)
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		r.logger.Error("failed to check deleted rows", "error", err)
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
