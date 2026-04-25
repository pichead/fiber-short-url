package repository

import (
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/pichead/short-core-api/internel/domain/entities"
	"github.com/pichead/short-core-api/internel/infrastructure/repository/model"
)

type APIKeyGormRepository struct {
	db *gorm.DB
}

func NewAPIKeyGormRepository(db *gorm.DB) *APIKeyGormRepository {
	return &APIKeyGormRepository{db: db}
}

func (r *APIKeyGormRepository) FindByKey(key string) (*entities.APIKey, error) {
	var m model.APIKeyModel
	if err := r.db.Where("key = ?", key).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *APIKeyGormRepository) FindByUserID(userID uuid.UUID) ([]*entities.APIKey, error) {
	var models []model.APIKeyModel
	if err := r.db.Where("user_id = ?", userID).Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.APIKey, len(models))
	for i, m := range models {
		result[i] = m.ToEntity()
	}
	return result, nil
}

func (r *APIKeyGormRepository) Save(apiKey *entities.APIKey) (*entities.APIKey, error) {
	m := model.FromAPIKeyEntity(apiKey)
	if err := r.db.Save(m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *APIKeyGormRepository) Revoke(id uuid.UUID) error {
	return r.db.Model(&model.APIKeyModel{}).Where("id = ?", id).Update("is_active", false).Error
}
