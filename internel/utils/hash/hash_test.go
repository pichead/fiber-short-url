package hash

import (
	"errors"
	"testing"
)

func TestGetHash(t *testing.T) {

	password := "mock_password"

	hashed, err := GetHash(password)

	if err != nil {
		t.Errorf("GetHash failed: %v", err)
	}

	if hashed == "" {
		t.Errorf("GetHash should return a non-empty hash")
	}

	if hashed == password {
		t.Errorf("GetHash should return a different hash than the password")
	}

}

func TestGetHashWithSaltLen(t *testing.T) {
	password := "mock_password"
	saltLen := 16
	hashed, err := GetHash(password, saltLen)

	if err != nil {
		t.Errorf("GetHash failed: %v", err)
	}

	if hashed == "" {
		t.Errorf("GetHash should return a non-empty hash")
	}

	if hashed == password {
		t.Errorf("GetHash should return a different hash than the password")
	}
}

func TestGetHashWithWrongSaltLen(t *testing.T) {
	password := "mock_password"
	saltLen := 0
	hashed, err := GetHash(password, saltLen)

	if err != nil {
		t.Errorf("GetHash failed: %v", err)
	}

	if hashed == "" {
		t.Errorf("GetHash should return a non-empty hash")
	}

	if hashed == password {
		t.Errorf("GetHash should return a different hash than the password")
	}
}

func TestGetHashRandReadError(t *testing.T) {
	originalRandRead := randRead
	defer func() {
		randRead = originalRandRead
	}()

	randRead = func(_ []byte) (int, error) {
		return 0, errors.New("mock rand read error")
	}

	_, err := GetHash("mock_password")
	if err == nil {
		t.Errorf("GetHash should fail when randRead returns error")
	}

}

func TestGetHashRandReadMockSuccess(t *testing.T) {
	originalRandRead := randRead
	defer func() {
		randRead = originalRandRead
	}()

	called := false
	randRead = func(b []byte) (int, error) {
		called = true
		for i := range b {
			b[i] = byte(i + 1)
		}
		return len(b), nil
	}

	hashed, err := GetHash("mock_password", 16)
	if err != nil {
		t.Errorf("GetHash failed with mocked randRead: %v", err)
	}
	if !called {
		t.Errorf("mocked randRead should be called")
	}
	if hashed == "" {
		t.Errorf("GetHash should return a non-empty hash")
	}
}
