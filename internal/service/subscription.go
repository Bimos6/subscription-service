package service

import (
	"fmt"
	"regexp"

	"github.com/Bimos6/subscription-service/internal/model"
	"github.com/Bimos6/subscription-service/internal/repository"
	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) validateDate(date string) bool {
	match, _ := regexp.MatchString("^(0[1-9]|1[0-2])-[0-9]{4}$", date)
	return match
}

func (s *SubscriptionService) Create(req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	if req.ServiceName == "" {
		return nil, fmt.Errorf("service_name is required")
	}
	if req.Price <= 0 {
		return nil, fmt.Errorf("price must be positive")
	}
	if !s.validateDate(req.StartDate) {
		return nil, fmt.Errorf("start_date must be in MM-YYYY format")
	}
	if req.EndDate != nil && !s.validateDate(*req.EndDate) {
		return nil, fmt.Errorf("end_date must be in MM-YYYY format")
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id format: %w", err)
	}

	sub := &model.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := s.repo.Create(sub); err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	return sub, nil
}

func (s *SubscriptionService) GetByID(id string) (*model.Subscription, error) {
	uuid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id format: %w", err)
	}
	return s.repo.GetByID(uuid)
}

func (s *SubscriptionService) Update(id string, req *model.UpdateSubscriptionRequest) error {
	uuid, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid id format: %w", err)
	}

	exists, err := s.repo.Exists(uuid)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("subscription not found")
	}

	updates := make(map[string]interface{})

	if req.ServiceName != nil {
		updates["service_name"] = *req.ServiceName
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}
	if req.StartDate != nil {
		if !s.validateDate(*req.StartDate) {
			return fmt.Errorf("start_date must be in MM-YYYY format")
		}
		updates["start_date"] = *req.StartDate
	}
	if req.EndDate != nil {
		if *req.EndDate != "" && !s.validateDate(*req.EndDate) {
			return fmt.Errorf("end_date must be in MM-YYYY format")
		}
		updates["end_date"] = *req.EndDate
	}

	return s.repo.Update(uuid, updates)
}

func (s *SubscriptionService) Delete(id string) error {
	uuid, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid id format: %w", err)
	}
	return s.repo.Delete(uuid)
}

func (s *SubscriptionService) List(limit, offset int) ([]model.Subscription, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(limit, offset)
}

func (s *SubscriptionService) GetTotalCost(userID, serviceName, startMonth, endMonth string) (int, error) {
	if !s.validateDate(startMonth) || !s.validateDate(endMonth) {
		return 0, fmt.Errorf("dates must be in MM-YYYY format")
	}

	var parsedUserID *uuid.UUID
	if userID != "" {
		uid, err := uuid.Parse(userID)
		if err != nil {
			return 0, fmt.Errorf("invalid user_id format: %w", err)
		}
		parsedUserID = &uid
	}

	var parsedServiceName *string
	if serviceName != "" {
		parsedServiceName = &serviceName
	}

	return s.repo.GetTotalCost(parsedUserID, parsedServiceName, startMonth, endMonth)
}
