package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
)

type URLModel struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;not null;index"`
	Original  string    `gorm:"column:original;type:text;not null"`
	Shortened string    `gorm:"column:shortened;type:varchar(255);not null"`
	Key       string    `gorm:"column:key;type:varchar(50);uniqueIndex;not null"`
	Count     int       `gorm:"column:count;default:0"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (URLModel) TableName() string {
	return "urls"
}

func (m *URLModel) ToEntity() *entities.URL {
	return &entities.URL{
		ID:        m.ID,
		UserID:    m.UserID,
		Original:  m.Original,
		Shortened: m.Shortened,
		Key:       m.Key,
		Count:     m.Count,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func FromURLEntity(e *entities.URL) *URLModel {
	return &URLModel{
		ID:        e.ID,
		UserID:    e.UserID,
		Original:  e.Original,
		Shortened: e.Shortened,
		Key:       e.Key,
		Count:     e.Count,
	}
}
