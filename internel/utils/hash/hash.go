package hash

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"

	"golang.org/x/crypto/argon2"
)

var randRead = rand.Read

const (
	Memory      = 64 * 1024 // 64MB
	Iterations  = 3
	Parallelism = 2
	SaltLength  = 16
	KeyLength   = 32
)

type HashOptional struct {
	saltLen int
}

func GetHash(password string, saltLength ...int) (string, error) {

	saltLen := 0
	if len(saltLength) > 0 {
		saltLen = saltLength[0]
	}

	if saltLen == 0 {
		saltLen = SaltLength
	}

	salt := make([]byte, saltLen)

	if _, err := randRead(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey(
		[]byte(password),
		salt,
		Iterations,
		Memory,
		Parallelism,
		KeyLength,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, Memory, Iterations, Parallelism, b64Salt, b64Hash)

	return encodedHash, nil
}

func VerifyHash(password, encodedHash string) (bool, error) {
	var version int
	var memory, iterations uint32
	var parallelism uint8
	var b64Salt, b64Hash string

	_, err := fmt.Sscanf(encodedHash,
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s",
		&version, &memory, &iterations, &parallelism, &b64Salt,
	)
	if err != nil {
		return false, errors.New("invalid hash format")
	}

	// split b64Salt$b64Hash manually
	for i := len(b64Salt) - 1; i >= 0; i-- {
		if b64Salt[i] == '$' {
			b64Hash = b64Salt[i+1:]
			b64Salt = b64Salt[:i]
			break
		}
	}

	salt, err := base64.RawStdEncoding.DecodeString(b64Salt)
	if err != nil {
		return false, err
	}
	hash, err := base64.RawStdEncoding.DecodeString(b64Hash)
	if err != nil {
		return false, err
	}

	keyLen := uint32(len(hash))
	computed := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLen)

	return subtle.ConstantTimeCompare(computed, hash) == 1, nil
}
