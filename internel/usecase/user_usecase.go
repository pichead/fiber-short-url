package usecase

import (
	"errors"

	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
	"github.com/pichead/short-core-api/internel/domain/repository"
	"github.com/pichead/short-core-api/internel/utils/hash"
)

type UserUsecase struct {
	userRepo repository.UserRepository
}

func NewUserUsecase(userRepo repository.UserRepository) *UserUsecase {
	return &UserUsecase{userRepo: userRepo}
}

func (u *UserUsecase) Register(email, username, password string) (*entities.User, error) {
	existing, err := u.userRepo.FindByEmail(email)
	if err == nil && existing != nil {
		return nil, errors.New("email already in use")
	}

	hashed, err := hash.GetHash(password)
	if err != nil {
		return nil, err
	}

	user := &entities.User{
		ID:       uuid.New(),
		Email:    email,
		Username: username,
		Password: hashed,
		IsActive: true,
	}

	return u.userRepo.Create(user)
}

func (u *UserUsecase) Login(email, password string) (*entities.User, error) {
	user, err := u.userRepo.FindByEmail(email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	ok, err := hash.VerifyHash(password, user.Password)
	if err != nil || !ok {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}

func (u *UserUsecase) GetByID(id uuid.UUID) (*entities.User, error) {
	return u.userRepo.FindByID(id)
}
