// Package authkit provides token generation/validation and password hashing helpers.
package authkit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	TypeAccess TokenType = "musak-access"
)

var ErrExpiredToken = errors.New("expired token")

func MakeAccessToken(userID uuid.UUID, secret string, ttl time.Duration) (string, error) {
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.RegisteredClaims{
			Issuer:    string(TypeAccess),
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(ttl)),
		},
	)

	return token.SignedString([]byte(secret))
}

func ValidateAccessToken(tokenString, secret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}
	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		&claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
			}
			return []byte(secret), nil
		},
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return uuid.Nil, ErrExpiredToken
		}
		return uuid.Nil, err
	}
	if !parsedToken.Valid {
		return uuid.Nil, errors.New("invalid token")
	}

	userIDString, err := claims.GetSubject()
	if err != nil {
		return uuid.Nil, err
	}
	id, err := uuid.Parse(userIDString)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID: %w", err)
	}

	issuer, err := claims.GetIssuer()
	if err != nil {
		return uuid.Nil, err
	}
	if issuer != string(TypeAccess) {
		return uuid.Nil, errors.New("invalid issuer")
	}

	expDate, err := claims.GetExpirationTime()
	if err != nil {
		return uuid.Nil, err
	}
	if expDate.Before(time.Now()) {
		return uuid.Nil, ErrExpiredToken
	}

	return id, nil
}

func MakeRefreshToken() (string, error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", fmt.Errorf("make refresh token: %w", err)
	}
	return hex.EncodeToString(token), nil
}
