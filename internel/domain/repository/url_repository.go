package repository

import (
	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
)

type URLRepository interface {
	FindByID(id uuid.UUID) (*entities.URL, error)
	FindByKey(key string) (*entities.URL, error)
	FindByUserID(userID uuid.UUID) ([]*entities.URL, error)
	Save(url *entities.URL) (*entities.URL, error)
	IncrementCount(id uuid.UUID) error
	Delete(id uuid.UUID) error
}
