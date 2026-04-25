package repository

import (
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/pichead/short-core-api/internel/domain/entities"
	"github.com/pichead/short-core-api/internel/infrastructure/repository/model"
)

type URLGormRepository struct {
	db *gorm.DB
}

func NewURLGormRepository(db *gorm.DB) *URLGormRepository {
	return &URLGormRepository{db: db}
}

func (r *URLGormRepository) FindByID(id uuid.UUID) (*entities.URL, error) {
	var m model.URLModel
	if err := r.db.Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *URLGormRepository) FindByKey(key string) (*entities.URL, error) {
	var m model.URLModel
	if err := r.db.Where("key = ?", key).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *URLGormRepository) FindByUserID(userID uuid.UUID) ([]*entities.URL, error) {
	var models []model.URLModel
	if err := r.db.Where("user_id = ?", userID).Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.URL, len(models))
	for i, m := range models {
		result[i] = m.ToEntity()
	}
	return result, nil
}

func (r *URLGormRepository) Save(url *entities.URL) (*entities.URL, error) {
	m := model.FromURLEntity(url)
	if err := r.db.Save(m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *URLGormRepository) IncrementCount(id uuid.UUID) error {
	return r.db.Model(&model.URLModel{}).Where("id = ?", id).
		UpdateColumn("count", gorm.Expr("count + 1")).Error
}

func (r *URLGormRepository) Delete(id uuid.UUID) error {
	return r.db.Where("id = ?", id).Delete(&model.URLModel{}).Error
}
