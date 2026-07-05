package internal

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	// TokenTypeAccess -
	TokenTypeAccess TokenType = "musak-access"
)

func MakeJWT(userID uuid.UUID, tokenSecret string) (string, error) {

	// secret to sign the token
	secret := []byte(tokenSecret)

	// token with claims
	token := jwt.NewWithClaims(
		jwt.SigningMethodES256,
		jwt.RegisteredClaims{
			Issuer:    string(TokenTypeAccess),
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate((time.Now().UTC().Add(30 * time.Minute))),
		},
	)

	// signed token
	return token.SignedString(secret)
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {

	// decode token string
	claimsStruct := jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		&claimsStruct,
		func(token *jwt.Token) (interface{}, error) { return []byte(tokenSecret), nil },
	)
	if err != nil {
		return uuid.Nil, err
	}

	// parse userID claim
	userIDString, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.Nil, err
	}
	id, err := uuid.Parse(userIDString)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// parse Issuer
	issuer, err := token.Claims.GetIssuer()
	if err != nil {
		return uuid.Nil, err
	}
	if issuer != string(TokenTypeAccess) {
		return uuid.Nil, errors.New("invalid issuer")
	}

	// Validate not expired
	expDate, err := token.Claims.GetExpirationTime()
	if err != nil {
		return uuid.Nil, err
	}
	if expDate.After(time.Now()) {
		return uuid.Nil, errors.New("Expired token.")
	}

	return id, nil
}
