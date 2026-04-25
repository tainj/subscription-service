package service

import (
	"context"
	"log/slog"

	"github.com/tainj/subscription-service/internal/http/dto"
	"github.com/tainj/subscription-service/internal/repository"
)

type Service struct {
	repo *repository.SubscriptionsRepository
	logger *slog.Logger
}

func NewService(repo *repository.SubscriptionsRepository, logger *slog.Logger) *Service {
	return &Service{
		repo: repo, 
		logger: logger.With(slog.String("layer", "service")),
	}
}

func (s *Service) CreateSubscription(ctx context.Context, req *dto.CreateSubscriptionRequest) (*dto.CreateSubscriptionResponse, error) {
	// Реализовать логику создания подписки, используя repo для доступа к данным
	return nil, nil
}
