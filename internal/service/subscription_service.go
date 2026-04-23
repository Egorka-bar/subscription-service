package service

import (
	"errors"
	"subscription-service/internal/model"
	"subscription-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

// Create
func (s *SubscriptionService) Create(req *model.SubscriptionRequest) (*model.Subscription, error) {
	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		return nil, errors.New("invalid start_date format, expected MM-YYYY")
	}
	var endDate *time.Time
	if req.EndDate != nil && *req.EndDate != "" {
		parsed, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			return nil, errors.New("invalid end_date format, expected MM-YYYY")
		}
		endDate = &parsed
		if endDate.Before(startDate) {
			return nil, errors.New("end_date cannot be before start_date")
		}
	}
	sub := &model.Subscription{
		ID:          uuid.New().String(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}
	if err := s.repo.Create(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

// GetByID
func (s *SubscriptionService) GetByID(id string) (*model.Subscription, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.repo.GetByID(id)
}

// GetAll
func (s *SubscriptionService) GetAll(userID, serviceName string) ([]model.Subscription, error) {
	return s.repo.GetAll(userID, serviceName)
}

// Update
func (s *SubscriptionService) Update(id string, req *model.SubscriptionRequest) (*model.Subscription, error) {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		return nil, errors.New("invalid start_date format, expected MM-YYYY")
	}
	var endDate *time.Time
	if req.EndDate != nil && *req.EndDate != "" {
		parsed, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			return nil, errors.New("invalid end_date format, expected MM-YYYY")
		}
		endDate = &parsed
		if endDate.Before(startDate) {
			return nil, errors.New("end_date cannot be before start_date")
		}
	}
	existing.ServiceName = req.ServiceName
	existing.Price = req.Price
	existing.UserID = req.UserID
	existing.StartDate = startDate
	existing.EndDate = endDate
	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// Delete
func (s *SubscriptionService) Delete(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return s.repo.Delete(id)
}

// GetTotalSum
func (s *SubscriptionService) GetTotalSum(userID, serviceName, startDateStr, endDateStr string) (int, error) {
	periodStart, err := time.Parse("01-2006", startDateStr)
	if err != nil {
		return 0, errors.New("invalid start_date format, expected MM-YYYY")
	}
	periodEnd, err := time.Parse("01-2006", endDateStr)
	if err != nil {
		return 0, errors.New("invalid end_date format, expected MM-YYYY")
	}
	if periodEnd.Before(periodStart) {
		return 0, errors.New("end_date cannot be before start_date")
	}
	// устанавливаем на первый день месяца для корректного сравнения
	periodStart = time.Date(periodStart.Year(), periodStart.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd = time.Date(periodEnd.Year(), periodEnd.Month(), 1, 0, 0, 0, 0, time.UTC)
	// последний день месяца включительно
	periodEnd = periodEnd.AddDate(0, 1, -1)
	return s.repo.GetTotalSumByPeriod(userID, serviceName, periodStart, periodEnd)
}
