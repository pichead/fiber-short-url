package entities

import (
	"time"

	"github.com/google/uuid"
)

type Stats struct {
	ID        uuid.UUID `json:"id"`
	URLID     uuid.UUID `json:"url_id"`
	Count     int       `json:"count"`
	Day       int       `json:"day"`
	Month     int       `json:"month"`
	Year      int       `json:"year"`
	UpdatedAt time.Time `json:"updated_at"`
}
