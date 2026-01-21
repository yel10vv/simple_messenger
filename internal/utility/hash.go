package utility

import (
	"crypto/rand"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	saltSize = 8
)

func HashPassword(password []byte, salt []byte) []byte {
	pass := argon2.IDKey([]byte(password), []byte(salt), 1, 64*1024, 4, 32)
	return append(salt, pass...)
}

func GenerateSalt() ([]byte, error) {
	salt := make([]byte, saltSize)
	_, err := io.ReadFull(rand.Reader, salt)
	if err != nil {
		return nil, err
	}
	return salt, nil
}
