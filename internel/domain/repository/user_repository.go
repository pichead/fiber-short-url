package repository

import (
	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
)

type UserRepository interface {
	Create(user *entities.User) (*entities.User, error)
	Update(user *entities.User) (*entities.User, error)
	FindByID(id uuid.UUID) (*entities.User, error)
	FindByEmail(email string) (*entities.User, error)
	FindAll() ([]*entities.User, error)
	FindAllActive() ([]*entities.User, error)
	Activeate(id uuid.UUID) error
	Deactivate(id uuid.UUID) error
	Delete(id uuid.UUID) error
}
