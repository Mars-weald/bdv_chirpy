package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	parmesan := argon2id.DefaultParams
	hash, err := argon2id.CreateHash(password, parmesan)
	if err != nil {
		return "", fmt.Errorf("ERROR hashing: %w", err)
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	ok, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("ERROR checking hash: %w", err)
	}
	return ok, nil
}
