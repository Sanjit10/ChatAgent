package authkit

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func HashPassword(value string) (string, error) {
	hash, err := argon2id.CreateHash(value, argon2id.DefaultParams)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

func ComparePassword(value, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(value, hash)
	if err != nil {
		return false, fmt.Errorf("compare password hash: %w", err)
	}
	return match, nil
}
