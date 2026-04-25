package usecase

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/pichead/short-core-api/internel/domain/entities"
	"github.com/pichead/short-core-api/internel/domain/repository"
)

const keyChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const keyLength = 6

type URLUsecase struct {
	urlRepo repository.URLRepository
	baseURL string
}

func NewURLUsecase(urlRepo repository.URLRepository, baseURL string) *URLUsecase {
	return &URLUsecase{urlRepo: urlRepo, baseURL: baseURL}
}

func (u *URLUsecase) Shorten(userID uuid.UUID, original string) (*entities.URL, error) {
	key := generateKey()
	shortened := fmt.Sprintf("%s/%s", u.baseURL, key)

	url := &entities.URL{
		ID:        uuid.New(),
		UserID:    userID,
		Original:  original,
		Shortened: shortened,
		Key:       key,
		Count:     0,
	}

	return u.urlRepo.Save(url)
}

func (u *URLUsecase) Resolve(key string) (*entities.URL, error) {
	url, err := u.urlRepo.FindByKey(key)
	if err != nil {
		return nil, errors.New("url not found")
	}

	if err := u.urlRepo.IncrementCount(url.ID); err != nil {
		return nil, err
	}

	return url, nil
}

func (u *URLUsecase) GetByUserID(userID uuid.UUID) ([]*entities.URL, error) {
	return u.urlRepo.FindByUserID(userID)
}

func (u *URLUsecase) Delete(id uuid.UUID, userID uuid.UUID) error {
	url, err := u.urlRepo.FindByID(id)
	if err != nil {
		return errors.New("url not found")
	}
	if url.UserID != userID {
		return errors.New("forbidden")
	}
	return u.urlRepo.Delete(id)
}

func generateKey() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, keyLength)
	for i := range b {
		b[i] = keyChars[r.Intn(len(keyChars))]
	}
	return string(b)
}
