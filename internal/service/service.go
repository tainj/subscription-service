package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/tainj/subscription-service/internal/domain"
	"github.com/tainj/subscription-service/internal/http/dto"
)

type SubscriptionRepository interface {
	// Здесь можно добавить методы для взаимодействия с репозиторием, например:
	CreateSubscription(ctx context.Context, subscription *domain.Subscription) (string, error)
}

type Service struct {
	repo SubscriptionRepository
	logger *slog.Logger
}

func NewService(repo SubscriptionRepository, logger *slog.Logger) *Service {
	return &Service{
		repo: repo, 
		logger: logger.With(slog.String("layer", "service")),
	}
}

func (s *Service) CreateSubscription(ctx context.Context, req *dto.CreateSubscriptionRequest) (*dto.CreateSubscriptionResponse, error) {
	if req == nil {
		return nil, errors.New("empty request")
	}

	if req.Price <= 0 {
		return nil, errors.New("price must be greater than zero")
	}

	s.logger.Info("creating subscription", "service_name", req.ServiceName, "user_id", req.UserID)

	subscription := &domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	subscriptionID, err := s.repo.CreateSubscription(ctx, subscription)
	if err != nil {
		s.logger.Error("failed to create subscription", "error", err)
		return nil, errors.New("failed to create subscription")
	}

	resp := &dto.CreateSubscriptionResponse{
		ID:          subscriptionID,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	return resp, nil
}
