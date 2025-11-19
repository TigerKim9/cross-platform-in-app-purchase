package services

import (
	"github.com/iap/go-backend/dto"
	"github.com/iap/go-backend/models"
	"github.com/iap/go-backend/repository"
)

type SubscriptionService struct {
	subscriptionRepo *repository.SubscriptionRepository
}

func NewSubscriptionService(subscriptionRepo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{
		subscriptionRepo: subscriptionRepo,
	}
}

func (s *SubscriptionService) GetAllSubscriptions(page, size int, sortBy, sortDir string) (*dto.PagedResponse, error) {
	subs, total, err := s.subscriptionRepo.FindAll(page, size, sortBy, sortDir)
	if err != nil {
		return nil, err
	}

	var responses []models.SubscriptionResponse
	for _, sub := range subs {
		responses = append(responses, sub.ToResponse())
	}

	result := dto.NewPagedResponse(responses, total, page, size)
	return &result, nil
}

func (s *SubscriptionService) GetSubscriptionsByUserID(userID string) ([]models.SubscriptionResponse, error) {
	subs, err := s.subscriptionRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	var responses []models.SubscriptionResponse
	for _, sub := range subs {
		responses = append(responses, sub.ToResponse())
	}

	return responses, nil
}

func (s *SubscriptionService) GetSubscriptionsByStatus(status string, page, size int, sortBy, sortDir string) (*dto.PagedResponse, error) {
	subs, total, err := s.subscriptionRepo.FindByStatus(models.SubscriptionStatus(status), page, size, sortBy, sortDir)
	if err != nil {
		return nil, err
	}

	var responses []models.SubscriptionResponse
	for _, sub := range subs {
		responses = append(responses, sub.ToResponse())
	}

	result := dto.NewPagedResponse(responses, total, page, size)
	return &result, nil
}
