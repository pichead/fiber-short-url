package jwt

import (
	"testing"
)

func TestJwtGenerate(t *testing.T) {

	secret := "mock_jwt_secret"
	payload := map[string]any{
		"username": "mock_username",
		"email":    "mock_email@example.com",
	}
	token, err := GenerateToken(secret, payload)
	if err != nil {
		t.Errorf("Generate JWT failed: %v", err)
	}

	if token == "" {
		t.Errorf("Generate JWT should return a non-empty token")
	}

}

func TestJwtNoSecret(t *testing.T) {
	_, err := GenerateToken("", map[string]any{})
	if err == nil {
		t.Errorf("Generate JWT should fail with empty secret")
	}
}

func TestJwtDecode(t *testing.T) {
	secret := "mock_jwt_secret"
	payload := map[string]any{
		"username": "mock_username",
		"email":    "mock_email@example.com",
	}
	token, err := GenerateToken(secret, payload)
	if err != nil {
		t.Errorf("Generate JWT failed: %v", err)
	}

	claims, err := DecodeToken(token, secret)
	if err != nil {
		t.Errorf("Decode JWT failed: %v", err)
	}

	if claims == nil {
		t.Errorf("Decode JWT should return non-empty claims")
	}

	if claims["username"] != payload["username"] {
		t.Errorf("Decode JWT username should match payload username")
	}

	if claims["email"] != payload["email"] {
		t.Errorf("Decode JWT email should match payload email")
	}
}

func TestJwtDecodeMatchPayload(t *testing.T) {

	secret := "mock_jwt_secret"
	payload := map[string]any{
		"username": "mock_username",
		"email":    "mock_email@example.com",
		"password": "mock_password",
	}

	token, err := GenerateToken(secret, payload)
	if err != nil {
		t.Errorf("Generate JWT failed: %v", err)
	}

	if token == "" {
		t.Errorf("Generate JWT should return a non-empty token")
	}

	claims, err := DecodeToken(token, secret)
	if err != nil {
		t.Errorf("Decode JWT failed: %v", err)
	}

	if claims == nil {
		t.Errorf("Decode JWT should return non-empty claims")
	}

	if claims["email"] != payload["email"] {
		t.Errorf("Decode JWT email should match payload email")
	}

	if claims["username"] != payload["username"] {
		t.Errorf("Decode JWT username should match payload username")
	}

	if claims["password"] == payload["password"] {
		t.Errorf("Decode JWT should not return password ")
	}
}

func TestInvalidToken(t *testing.T) {
	_, err := DecodeToken("invalid_token", "mock_jwt_secret")
	if err == nil {
		t.Errorf("Decode JWT should fail with invalid token")
	}
}

func TestDecodeTokenNoSecret(t *testing.T) {
	_, err := DecodeToken("mock_token", "")
	if err == nil {
		t.Errorf("Decode JWT should fail with empty secret")
	}
}

func TestDecodeTokenUnexpectedSigningMethod(t *testing.T) {
	tokenString := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6Im1vY2tfdXNlcm5hbWUifQ."

	_, err := DecodeToken(tokenString, "mock_jwt_secret")
	if err == nil {
		t.Errorf("Decode JWT should fail with unexpected signing method")
	}
}
