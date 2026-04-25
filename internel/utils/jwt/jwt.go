package jwt

import (
	"errors"
	"maps"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Jwt interface {
	GenerateToken(secret string, payload jwt.MapClaims) (string, error)
	DecodeToken(tokenString string, secret string) (jwt.MapClaims, error)
}

type jwtSecret struct {
}

func NewJwt() Jwt {
	return &jwtSecret{}
}

func (j *jwtSecret) GenerateToken(secret string, payload jwt.MapClaims) (string, error) {
	if secret == "" {
		return "", errors.New("secret is empty")
	}

	clonePayload := maps.Clone(payload)
	claims := jwt.MapClaims(clonePayload)

	if claims["password"] != nil {
		delete(claims, "password")
	}

	if claims["exp"] == nil {
		claims["exp"] = time.Now().Add(time.Hour * 72).Unix()
	}
	if claims["iat"] == nil {
		claims["iat"] = time.Now().Unix()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func (j *jwtSecret) DecodeToken(tokenString string, secret string) (jwt.MapClaims, error) {
	if secret == "" {
		return nil, errors.New("secret is empty")
	}

	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	return claims, nil
}
