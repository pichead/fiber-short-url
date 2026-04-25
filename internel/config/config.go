package config

import (
	"os"

	"github.com/joho/godotenv"
)

type AppEnv string

const (
	Dev  AppEnv = "dev"
	UAT  AppEnv = "uat"
	Prod AppEnv = "prod"
)

type Config struct {
	AppName         string
	AppEnv          AppEnv
	AppPort         string
	DB_HOST         string
	DB_PORT         string
	DB_USER         string
	DB_PASSWORD     string
	DB_NAME         string
	EMAIL_SENDER    string
	EMAIL_PASSWORD  string
	EMAIL_SMTP_HOST string
	EMAIL_SMTP_PORT string
}

func getEnv(key string, def string) string {
	value := os.Getenv(key)
	if value == "" {
		return def
	}
	return value
}

func GetConfig() *Config {
	_ = godotenv.Load()
	return &Config{
		AppName:         getEnv("APP_NAME", "fiber-short-url"),
		AppEnv:          AppEnv(getEnv("APP_ENV", string(Dev))),
		AppPort:         getEnv("APP_PORT", "8080"),
		DB_HOST:         getEnv("DB_HOST", "localhost"),
		DB_PORT:         getEnv("DB_PORT", "5432"),
		DB_USER:         getEnv("DB_USER", "root"),
		DB_PASSWORD:     getEnv("DB_PASSWORD", "root"),
		DB_NAME:         getEnv("DB_NAME", "fiber_short_url"),
		EMAIL_SENDER:    getEnv("EMAIL_SENDER", "example@example.com"),
		EMAIL_PASSWORD:  getEnv("EMAIL_PASSWORD", "mock_password"),
		EMAIL_SMTP_HOST: getEnv("EMAIL_SMTP_HOST", "smtp.gmail.com"),
		EMAIL_SMTP_PORT: getEnv("EMAIL_SMTP_PORT", "587"),
	}

}
