// Package auth implements user signup, login, token refresh, and token revocation.
package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/authkit"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/google/uuid"
)

var (
	ErrUserNotFound         = errors.New("user not found")
	ErrInvalidPassword      = errors.New("invalid password")
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrExpiredToken         = errors.New("expired refresh token")
	ErrRevokedToken         = errors.New("revoked refresh token")
)

type Store interface {
	CreateUser(context.Context, store.CreateUserParams) (store.User, error)
	GetUserByEmail(context.Context, string) (store.User, error)
	CreateRefreshToken(context.Context, store.CreateRefreshTokenParams) (store.RefreshToken, error)
	GetRefreshToken(context.Context, string) (store.RefreshToken, error)
	RevokeToken(context.Context, store.RevokeTokenParams) (store.RefreshToken, error)
}

type User struct {
	UserID    uuid.UUID `json:"user_id"`
	UserName  string    `json:"user_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SignUpInput struct {
	UserName string
	Email    string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginResult struct {
	User         User
	AccessToken  string
	RefreshToken string
}

type RefreshInput struct {
	RefreshToken string
}

type RefreshResult struct {
	AccessToken string
}

type RevokeInput struct {
	RefreshToken string
}

type Service struct {
	store           Store
	tokenSecret     string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

func NewService(store Store, tokenSecret string) *Service {
	return &Service{
		store:           store,
		tokenSecret:     tokenSecret,
		accessTokenTTL:  30 * time.Minute,
		refreshTokenTTL: 24 * time.Hour,
	}
}

func toUser(user store.User) User {
	return User{
		UserID:    user.UserID,
		UserName:  user.UserName,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func (s *Service) SignUp(ctx context.Context, input SignUpInput) (User, error) {
	hash, err := authkit.HashPassword(input.Password)
	if err != nil {
		return User{}, err
	}

	user, err := s.store.CreateUser(ctx, store.CreateUserParams{
		UserName:     input.UserName,
		Email:        input.Email,
		PasswordHash: hash,
	})
	if err != nil {
		return User{}, err
	}

	return toUser(user), nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	user, err := s.store.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return LoginResult{}, ErrUserNotFound
	}

	match, err := authkit.ComparePassword(input.Password, user.PasswordHash)
	if err != nil {
		return LoginResult{}, err
	}
	if !match {
		return LoginResult{}, ErrInvalidPassword
	}

	accessToken, err := authkit.MakeAccessToken(user.UserID, s.tokenSecret, s.accessTokenTTL)
	if err != nil {
		return LoginResult{}, err
	}

	refreshToken, err := authkit.MakeRefreshToken()
	if err != nil {
		return LoginResult{}, err
	}

	storedToken, err := s.store.CreateRefreshToken(ctx, store.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.UserID,
		ExpiresAt: time.Now().Add(s.refreshTokenTTL),
	})
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		User:         toUser(user),
		AccessToken:  accessToken,
		RefreshToken: storedToken.Token,
	}, nil
}

func (s *Service) Refresh(ctx context.Context, input RefreshInput) (RefreshResult, error) {
	refreshToken, err := s.store.GetRefreshToken(ctx, input.RefreshToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RefreshResult{}, ErrRefreshTokenNotFound
		}
		return RefreshResult{}, err
	}

	if refreshToken.RevokedAt.Valid {
		return RefreshResult{}, ErrRevokedToken
	}
	if refreshToken.ExpiresAt.Before(time.Now()) {
		return RefreshResult{}, ErrExpiredToken
	}

	accessToken, err := authkit.MakeAccessToken(refreshToken.UserID, s.tokenSecret, s.accessTokenTTL)
	if err != nil {
		return RefreshResult{}, err
	}
	return RefreshResult{
		AccessToken: accessToken,
	}, nil
}

func (s *Service) Revoke(ctx context.Context, input RevokeInput) error {
	_, err := s.store.RevokeToken(ctx, store.RevokeTokenParams{
		RevokedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		Token: input.RefreshToken,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRefreshTokenNotFound
		}
		return err
	}

	return nil
}
