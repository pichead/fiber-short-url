package hash

import (
	"crypto/rand"
	"encoding/base64"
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
