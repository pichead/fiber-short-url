package db

import (
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

func Connect() *gorm.DB {
	db, err := gorm.Open("postgres", "host=localhost user=root password=root dbname=fiber_short_url port=5432 sslmode=disable")
	if err != nil {
		panic("failed to connect database")
	}

	return db
}
