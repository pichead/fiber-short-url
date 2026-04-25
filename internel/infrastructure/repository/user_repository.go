package repository

import (
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/pichead/short-core-api/internel/domain/entities"
	"github.com/pichead/short-core-api/internel/infrastructure/repository/model"
)

type UserGormRepository struct {
	db *gorm.DB
}

func NewUserGormRepository(db *gorm.DB) *UserGormRepository {
	return &UserGormRepository{db: db}
}

func (r *UserGormRepository) Create(user *entities.User) (*entities.User, error) {
	m := model.FromUserEntity(user)
	if err := r.db.Create(m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *UserGormRepository) Update(user *entities.User) (*entities.User, error) {
	m := model.FromUserEntity(user)
	if err := r.db.Save(m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *UserGormRepository) FindByID(id uuid.UUID) (*entities.User, error) {
	var m model.UserModel
	if err := r.db.Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *UserGormRepository) FindByEmail(email string) (*entities.User, error) {
	var m model.UserModel
	if err := r.db.Where("email = ?", email).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *UserGormRepository) FindAll() ([]*entities.User, error) {
	var models []model.UserModel
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.User, len(models))
	for i, m := range models {
		result[i] = m.ToEntity()
	}
	return result, nil
}

func (r *UserGormRepository) FindAllActive() ([]*entities.User, error) {
	var models []model.UserModel
	if err := r.db.Where("is_active = ?", true).Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.User, len(models))
	for i, m := range models {
		result[i] = m.ToEntity()
	}
	return result, nil
}

func (r *UserGormRepository) Activeate(id uuid.UUID) error {
	return r.db.Model(&model.UserModel{}).Where("id = ?", id).Update("is_active", true).Error
}

func (r *UserGormRepository) Deactivate(id uuid.UUID) error {
	return r.db.Model(&model.UserModel{}).Where("id = ?", id).Update("is_active", false).Error
}

func (r *UserGormRepository) Delete(id uuid.UUID) error {
	return r.db.Where("id = ?", id).Delete(&model.UserModel{}).Error
}
