package config

import (
	"testing"
)

func TestGetConfig(t *testing.T) {
	config := GetConfig()

	if config.AppName != "fiber-short-url" {
		t.Errorf("GetConfig() = %v, want %v", config.AppName, "fiber-short-url")
	}
	if config.AppEnv != Dev {
		t.Errorf("GetConfig() = %v, want %v", config.AppEnv, Dev)
	}
	if config.AppPort != "8080" {
		t.Errorf("GetConfig() = %v, want %v", config.AppPort, "8080")
	}
	if config.DB_HOST != "localhost" {
		t.Errorf("GetConfig() = %v, want %v", config.DB_HOST, "localhost")
	}
	if config.DB_PORT != "5432" {
		t.Errorf("GetConfig() = %v, want %v", config.DB_PORT, "5432")
	}
	if config.DB_USER != "root" {
		t.Errorf("GetConfig() = %v, want %v", config.DB_USER, "root")
	}
	if config.DB_PASSWORD != "root" {
		t.Errorf("GetConfig() = %v, want %v", config.DB_PASSWORD, "root")
	}
}
