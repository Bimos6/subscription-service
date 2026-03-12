package repository

import (
	"errors"

	"github.com/Bimos6/subscription-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SubscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(sub *model.Subscription) error {
	return r.db.Create(sub).Error
}

func (r *SubscriptionRepository) GetByID(id uuid.UUID) (*model.Subscription, error) {
	var sub model.Subscription
	err := r.db.First(&sub, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sub, err
}

func (r *SubscriptionRepository) Update(id uuid.UUID, updates map[string]interface{}) error {
	return r.db.Model(&model.Subscription{}).Where("id = ?", id).Updates(updates).Error
}

func (r *SubscriptionRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Subscription{}, "id = ?", id).Error
}

func (r *SubscriptionRepository) List(limit, offset int) ([]model.Subscription, error) {
	var subscriptions []model.Subscription
	err := r.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&subscriptions).Error
	return subscriptions, err
}

func (r *SubscriptionRepository) GetTotalCost(userID *uuid.UUID, serviceName *string, startMonth, endMonth string) (int, error) {
	query := r.db.Model(&model.Subscription{})
	query = query.Where("start_date <= ? AND (end_date >= ? OR end_date IS NULL)", endMonth, startMonth)

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	if serviceName != nil {
		query = query.Where("service_name = ?", *serviceName)
	}

	var total int
	err := query.Select("COALESCE(SUM(price), 0)").Scan(&total).Error
	return total, err
}

func (r *SubscriptionRepository) Exists(id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&model.Subscription{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
