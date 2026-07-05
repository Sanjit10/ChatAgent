package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Type string

const (
	TypeAccess Type = "musak-access"
)

var ErrExpired = errors.New("expired token")

func MakeAccess(userID uuid.UUID, secret string, ttl time.Duration) (string, error) {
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

func ValidateAccess(tokenString, secret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}
	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		&claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
			}
			return []byte(secret), nil
		},
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return uuid.Nil, ErrExpired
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
		return uuid.Nil, ErrExpired
	}

	return id, nil
}
