package repository

import (
	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
)

type APIKeyRepository interface {
	FindByKey(key string) (*entities.APIKey, error)
	FindByUserID(userID uuid.UUID) ([]*entities.APIKey, error)
	Save(apiKey *entities.APIKey) (*entities.APIKey, error)
	Revoke(id uuid.UUID) error
}
