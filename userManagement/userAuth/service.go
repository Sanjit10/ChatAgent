package userauth

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"time"

	"github.com/Sanjit10/ChatServer/internal/token"
	"github.com/Sanjit10/ChatServer/sqlDB"
	"github.com/Sanjit10/ChatServer/userManagement/internal/password"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidPassword = errors.New("invalid password")
)

var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrExpiredToken         = errors.New("expired refresh token")
	ErrRevokedToken         = errors.New("revoked refresh token")
)

type Service struct {
	dbQueries       *sqlDB.Queries
	tokenSecret     string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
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

func NewService(dbQueries *sqlDB.Queries) *Service {
	return &Service{
		dbQueries:       dbQueries,
		tokenSecret:     os.Getenv("JWT_SECRET"),
		accessTokenTTL:  30 * time.Minute,
		refreshTokenTTL: 24 * time.Hour,
	}
}

func newUser(user sqlDB.User) User {
	return User{
		UserID:    user.UserID,
		UserName:  user.UserName,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func (s *Service) SignUp(ctx context.Context, input SignUpInput) (User, error) {
	hash, err := password.Hash(input.Password)
	if err != nil {
		return User{}, err
	}

	user, err := s.dbQueries.CreateUser(ctx, sqlDB.CreateUserParams{
		UserName:     input.UserName,
		Email:        input.Email,
		PasswordHash: hash,
	})
	if err != nil {
		return User{}, err
	}

	return newUser(user), nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	user, err := s.dbQueries.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return LoginResult{}, ErrUserNotFound
	}

	match, err := password.Compare(input.Password, user.PasswordHash)
	if err != nil {
		return LoginResult{}, err
	}
	if !match {
		return LoginResult{}, ErrInvalidPassword
	}

	accessToken, err := token.MakeAccess(user.UserID, s.tokenSecret, s.accessTokenTTL)
	if err != nil {
		return LoginResult{}, err
	}

	refreshToken, err := token.MakeRefresh()
	if err != nil {
		return LoginResult{}, err
	}

	storedToken, err := s.dbQueries.CreateRefreshToken(ctx, sqlDB.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.UserID,
		ExpiresAt: time.Now().Add(s.refreshTokenTTL),
	})
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		User:         newUser(user),
		AccessToken:  accessToken,
		RefreshToken: storedToken.Token,
	}, nil
}

func (s *Service) Refresh(ctx context.Context, input RefreshInput) (RefreshResult, error) {
	// Get refresh token
	refreshToken, err := s.dbQueries.GetRefreshToken(ctx, input.RefreshToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RefreshResult{}, ErrRefreshTokenNotFound
		}
		return RefreshResult{}, err
	}

	// Check if refresh token is expired or revoked
	if refreshToken.RevokedAt.Valid {
		return RefreshResult{}, ErrRevokedToken
	}
	if refreshToken.ExpiresAt.Before(time.Now()) {
		return RefreshResult{}, ErrExpiredToken
	}

	// for valid refresh token generate access token and return
	accessToken, err := token.MakeAccess(refreshToken.UserID, s.tokenSecret, s.accessTokenTTL)
	if err != nil {
		return RefreshResult{}, err
	}
	return RefreshResult{
		AccessToken: accessToken,
	}, err
}

func (s *Service) Revoke(ctx context.Context, input RevokeInput) error {
	_, err := s.dbQueries.RevokeToken(ctx, sqlDB.RevokeTokenParams{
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
