package token

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func MakeRefresh() (string, error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", fmt.Errorf("make refresh token: %w", err)
	}
	return hex.EncodeToString(token), nil
}
