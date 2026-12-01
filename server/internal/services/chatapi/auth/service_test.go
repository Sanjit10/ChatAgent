package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/authkit"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/google/uuid"
)

type memoryAuthStore struct {
	usersByEmail map[string]store.User
	tokens       map[string]store.RefreshToken
}

func newMemoryAuthStore() *memoryAuthStore {
	return &memoryAuthStore{
		usersByEmail: make(map[string]store.User),
		tokens:       make(map[string]store.RefreshToken),
	}
}

func (s *memoryAuthStore) CreateUser(_ context.Context, params store.CreateUserParams) (store.User, error) {
	user := store.User{
		UserID:       uuid.New(),
		UserName:     params.UserName,
		Email:        params.Email,
		PasswordHash: params.PasswordHash,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	s.usersByEmail[params.Email] = user
	return user, nil
}

func (s *memoryAuthStore) GetUserByEmail(_ context.Context, email string) (store.User, error) {
	user, ok := s.usersByEmail[email]
	if !ok {
		return store.User{}, sql.ErrNoRows
	}
	return user, nil
}

func (s *memoryAuthStore) CreateRefreshToken(_ context.Context, params store.CreateRefreshTokenParams) (store.RefreshToken, error) {
	token := store.RefreshToken{
		Token:     params.Token,
		UserID:    params.UserID,
		ExpiresAt: params.ExpiresAt,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	s.tokens[params.Token] = token
	return token, nil
}

func (s *memoryAuthStore) GetRefreshToken(_ context.Context, token string) (store.RefreshToken, error) {
	stored, ok := s.tokens[token]
	if !ok {
		return store.RefreshToken{}, sql.ErrNoRows
	}
	return stored, nil
}

func (s *memoryAuthStore) RevokeToken(_ context.Context, params store.RevokeTokenParams) (store.RefreshToken, error) {
	stored, ok := s.tokens[params.Token]
	if !ok {
		return store.RefreshToken{}, sql.ErrNoRows
	}
	stored.RevokedAt = params.RevokedAt
	s.tokens[params.Token] = stored
	return stored, nil
}

func TestAuthLifecycleAndHTTPEndpoints(t *testing.T) {
	mem := newMemoryAuthStore()
	svc := NewService(mem, "test-secret")
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	doJSON := func(method, path string, body any, bearer string) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, path, &buf)
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	signupRec := doJSON(http.MethodPost, "/api/signup", map[string]string{
		"user_name": "alice",
		"email":     "alice@example.test",
		"password":  "secret-pass",
	}, "")
	if signupRec.Code != http.StatusCreated {
		t.Fatalf("signup status = %d; want 201 (%s)", signupRec.Code, signupRec.Body.String())
	}

	badLogin := doJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "alice@example.test",
		"password": "wrong",
	}, "")
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("bad password status = %d; want 401", badLogin.Code)
	}

	loginRec := doJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "alice@example.test",
		"password": "secret-pass",
	}, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status = %d; want 200", loginRec.Code)
	}
	var loginResp struct {
		User
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(loginRec.Body).Decode(&loginResp); err != nil {
		t.Fatal(err)
	}
	userID, err := authkit.ValidateAccessToken(loginResp.AccessToken, "test-secret")
	if err != nil || userID != loginResp.UserID {
		t.Fatalf("access token invalid: userID=%v err=%v", userID, err)
	}

	refreshRec := doJSON(http.MethodPost, "/api/refresh", nil, loginResp.RefreshToken)
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d; want 200", refreshRec.Code)
	}

	revokeRec := doJSON(http.MethodPost, "/api/revoke", nil, loginResp.RefreshToken)
	if revokeRec.Code != http.StatusNoContent {
		t.Fatalf("revoke status = %d; want 204", revokeRec.Code)
	}

	revokedRefresh := doJSON(http.MethodPost, "/api/refresh", nil, loginResp.RefreshToken)
	if revokedRefresh.Code != http.StatusUnauthorized {
		t.Fatalf("revoked refresh status = %d; want 401", revokedRefresh.Code)
	}
	if _, err := svc.Refresh(t.Context(), RefreshInput{RefreshToken: loginResp.RefreshToken}); !errors.Is(err, ErrRevokedToken) {
		t.Fatalf("expected ErrRevokedToken; got %v", err)
	}
}
