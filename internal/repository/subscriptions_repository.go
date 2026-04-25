package repository

import (
	// "context"
	// "github.com/tainj/subscription-service/internal/domain"
	"github.com/tainj/subscription-service/internal/db"
)

type SubscriptionsRepository struct {
	db *db.DB
}

func NewSubscriptionsRepository(db *db.DB) *SubscriptionsRepository {
	return &SubscriptionsRepository{db: db}
}
