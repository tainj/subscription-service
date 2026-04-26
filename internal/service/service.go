package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/tainj/subscription-service/internal/domain"
	"github.com/tainj/subscription-service/internal/http/dto"
)

type SubscriptionRepository interface {
	CreateSubscription(ctx context.Context, subscription *domain.Subscription) (string, error)
	ListSubscriptions(ctx context.Context, filter *domain.ListSubscriptionsFilter) ([]*domain.Subscription, int, error)
	GetSubscriptionsSummary(ctx context.Context, filter *domain.SubscriptionsSummaryFilter) (*domain.SubscriptionsSummary, error)
	GetSubscription(ctx context.Context, id string) (*domain.Subscription, error)
	UpdateSubscription(ctx context.Context, subscription *domain.Subscription) (*domain.Subscription, error)
	DeleteSubscription(ctx context.Context, id string) error
}

type Service struct {
	repo   SubscriptionRepository
	logger *slog.Logger
}

func NewService(repo SubscriptionRepository, logger *slog.Logger) *Service {
	return &Service{
		repo:   repo,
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

func (s *Service) ListSubscriptions(ctx context.Context, req *dto.ListSubscriptionsRequest) (*dto.ListSubscriptionsResponse, error) {
	if req == nil {
		return nil, errors.New("empty request")
	}

	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	s.logger.Info("listing subscriptions", "user_id", req.UserID, "service_name", req.ServiceName, "limit", req.Limit, "offset", req.Offset)

	filter := &domain.ListSubscriptionsFilter{
		UserID:      req.UserID,
		ServiceName: req.ServiceName,
		StartFrom:   req.StartFrom,
		StartTo:     req.StartTo,
		Limit:       req.Limit,
		Offset:      req.Offset,
	}

	subscriptions, total, err := s.repo.ListSubscriptions(ctx, filter)
	if err != nil {
		s.logger.Error("failed to list subscriptions", "error", err)
		return nil, errors.New("failed to list subscriptions")
	}

	items := make([]dto.GetSubscriptionResponse, len(subscriptions))
	for i, sub := range subscriptions {
		items[i] = dto.GetSubscriptionResponse{
			ID:          sub.ID,
			ServiceName: sub.ServiceName,
			Price:       sub.Price,
			UserID:      sub.UserID,
			StartDate:   sub.StartDate,
			EndDate:     sub.EndDate,
		}
	}

	return &dto.ListSubscriptionsResponse{
		Items:  items,
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}

func (s *Service) GetSubscriptionsSummary(ctx context.Context, req *dto.GetSubscriptionSummaryRequest) (*dto.GetSubscriptionSummaryResponse, error) {
	if req == nil {
		return nil, errors.New("empty request")
	}

	s.logger.Info("getting subscriptions summary", "user_id", req.UserID, "service_name", req.ServiceName, "from", req.From, "to", req.To)

	filter := &domain.SubscriptionsSummaryFilter{
		UserID:      req.UserID,
		ServiceName: req.ServiceName,
		From:        req.From,
		To:          req.To,
	}

	summary, err := s.repo.GetSubscriptionsSummary(ctx, filter)
	if err != nil {
		s.logger.Error("failed to get subscriptions summary", "error", err)
		return nil, errors.New("failed to get subscriptions summary")
	}

	return &dto.GetSubscriptionSummaryResponse{
		Total:    summary.Total,
		Currency: "RUB",
		From:     req.From,
		To:       req.To,
	}, nil
}

func (s *Service) GetSubscription(ctx context.Context, req *dto.GetSubscriptionRequest) (*dto.GetSubscriptionResponse, error) {
	if req == nil {
		return nil, errors.New("empty request")
	}

	s.logger.Info("getting subscription", "id", req.ID)

	id := req.ID

	subscription, err := s.repo.GetSubscription(ctx, id)
	if err != nil {
		s.logger.Error("failed to get subscription", "error", err)
		return nil, errors.New("failed to get subscription")
	}

	if subscription == nil {
		return nil, errors.New("subscription not found")
	}

	return &dto.GetSubscriptionResponse{
		ID:          subscription.ID,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID,
		StartDate:   subscription.StartDate,
		EndDate:     subscription.EndDate,
	}, nil
}

func (s *Service) UpdateSubscription(ctx context.Context, req *dto.UpdateSubscriptionRequest, id string) (*dto.UpdateSubscriptionResponse, error) {
	if req == nil {
		return nil, errors.New("empty request")
	}

	s.logger.Info("updating subscription", "id", id)

	subscription, err := s.repo.GetSubscription(ctx, id)
	if err != nil {
		s.logger.Error("failed to get subscription for update", "error", err)
		return nil, errors.New("failed to get subscription for update")
	}

	if subscription == nil {
		return nil, errors.New("subscription not found")
	}

	if req.ServiceName != nil {
		subscription.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		subscription.Price = *req.Price
	}
	if req.StartDate != nil {
		subscription.StartDate = *req.StartDate
	}
	if req.EndDate != nil {
		subscription.EndDate = req.EndDate
	}

	subscription, err = s.repo.UpdateSubscription(ctx, subscription)
	
	if err != nil {
		s.logger.Error("failed to update subscription", "error", err)
		return nil, errors.New("failed to update subscription")
	}

	return &dto.UpdateSubscriptionResponse{
		ID:          subscription.ID,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		StartDate:   subscription.StartDate,
		EndDate:     subscription.EndDate,
	}, nil
}

func (s *Service) DeleteSubscription(ctx context.Context, req *dto.DeleteSubscriptionRequest) (*dto.DeleteSubscriptionResponse, error) {
	if req == nil {
		return nil, errors.New("empty request")
	}

	var id string = req.ID

	s.logger.Info("deleting subscription", "id", id)

	err := s.repo.DeleteSubscription(ctx, id)
	if err != nil {
		s.logger.Error("failed to delete subscription", "error", err)
		return nil, errors.New("failed to delete subscription")
	}

	return &dto.DeleteSubscriptionResponse{
		ID: id,
	}, nil
}