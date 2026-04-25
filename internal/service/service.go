package service

import (
	"github.com/tainj/subscription-service/internal/repository"
)

type Service struct {
	repo *repository.SubscriptionsRepository
}

func NewService(repo *repository.SubscriptionsRepository) *Service {
	return &Service{repo: repo}
}
