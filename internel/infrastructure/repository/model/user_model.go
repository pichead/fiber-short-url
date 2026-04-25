package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
)

type UserModel struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Email     string    `gorm:"column:email;type:varchar(255);uniqueIndex;not null"`
	Password  string    `gorm:"column:password;type:varchar(255);not null"`
	Username  string    `gorm:"column:username;type:varchar(255);not null"`
	IsActive  bool      `gorm:"column:is_active;default:true"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (UserModel) TableName() string {
	return "user"
}

func (m *UserModel) ToEntity() *entities.User {
	return &entities.User{
		ID:        m.ID,
		Email:     m.Email,
		Password:  m.Password,
		Username:  m.Username,
		IsActive:  m.IsActive,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// FromUserEntity แปลงจาก Entity (Domain) เป็น Model (Infra)
func FromUserEntity(e *entities.User) *UserModel {
	return &UserModel{
		ID:       e.ID,
		Email:    e.Email,
		Password: e.Password,
		Username: e.Username,
		IsActive: e.IsActive,
	}
}
