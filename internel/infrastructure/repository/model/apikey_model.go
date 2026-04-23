package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/pichead/movie-app-core-api/internel/entities"
)

// APIKeyModel คือ Database Model (Infrastructure Layer)
// ใช้สำหรับคุยกับ Database ผ่าน GORM เท่านั้น
type APIKeyModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Key       string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	IsActive  bool      `gorm:"default:true"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// TableName กำหนดชื่อตารางใน Database
func (APIKeyModel) TableName() string {
	return "api_keys"
}

// ToEntity แปลงจาก Model (Infra) กลับเป็น Entity (Domain)
func (m *APIKeyModel) ToEntity() *entities.APIKey {
	return &entities.APIKey{
		ID:        m.ID,
		UserID:    m.UserID,
		Key:       m.Key,
		IsActive:  m.IsActive,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// FromEntity แปลงจาก Entity (Domain) เป็น Model (Infra)
func FromEntity(e *entities.APIKey) *APIKeyModel {
	return &APIKeyModel{
		ID:        e.ID,
		UserID:    e.UserID,
		Key:       e.Key,
		IsActive:  e.IsActive,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}
