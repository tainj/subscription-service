package domain

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Subscription struct {
	ID          string    `json:"id" db:"id"`
	ServiceName string    `json:"service_name" db:"service_name"`
	Price       int       `json:"price" db:"price"`
	UserID      string    `json:"user_id" db:"user_id"`
	StartDate   string    `json:"start_date" db:"start_date"`
	EndDate     *string   `json:"end_date" db:"end_date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type ListSubscriptionsFilter struct {
	UserID      string
	ServiceName string
	StartFrom   string
	StartTo     string
	Limit       int
	Offset      int
}

type SubscriptionsSummaryFilter struct {
	UserID      string
	ServiceName string
	From        string
	To          string
}

type SubscriptionsSummary struct {
	Total int
}
