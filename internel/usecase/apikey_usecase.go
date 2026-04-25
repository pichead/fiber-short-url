package usecase

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
	"github.com/pichead/short-core-api/internel/domain/repository"
)

type APIKeyUsecase struct {
	apiKeyRepo repository.APIKeyRepository
}

func NewAPIKeyUsecase(apiKeyRepo repository.APIKeyRepository) *APIKeyUsecase {
	return &APIKeyUsecase{apiKeyRepo: apiKeyRepo}
}

func (u *APIKeyUsecase) Generate(userID uuid.UUID) (*entities.APIKey, error) {
	key, err := generateAPIKey()
	if err != nil {
		return nil, err
	}

	apiKey := &entities.APIKey{
		ID:       uuid.New(),
		UserID:   userID,
		Key:      key,
		IsActive: true,
	}

	return u.apiKeyRepo.Save(apiKey)
}

func (u *APIKeyUsecase) GetByUserID(userID uuid.UUID) ([]*entities.APIKey, error) {
	return u.apiKeyRepo.FindByUserID(userID)
}

func (u *APIKeyUsecase) Validate(key string) (*entities.APIKey, error) {
	return u.apiKeyRepo.FindByKey(key)
}

func (u *APIKeyUsecase) Revoke(id uuid.UUID) error {
	return u.apiKeyRepo.Revoke(id)
}

func generateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
