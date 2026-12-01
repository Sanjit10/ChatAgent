package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/httpx"
)

type Handler struct {
	auth *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{auth: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/signup", h.SignUpHandler)
	mux.HandleFunc("POST /api/login", h.LoginHandler)
	mux.HandleFunc("POST /api/refresh", h.RefreshHandler)
	mux.HandleFunc("POST /api/revoke", h.RevokeHandler)
}

func (h *Handler) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		UserName string `json:"user_name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type response struct {
		User
	}

	var params parameters
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Malformed Body.", err)
		return
	}

	user, err := h.auth.SignUp(r.Context(), SignUpInput(params))
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "Error creating user.", err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, response{User: user})
}

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type response struct {
		User
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}

	var params parameters
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Bad request body.", err)
		return
	}

	result, err := h.auth.Login(r.Context(), LoginInput(params))
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			httpx.WriteError(w, http.StatusNotFound, "User not found.", err)
		case errors.Is(err, ErrInvalidPassword):
			httpx.WriteError(w, http.StatusUnauthorized, "Wrong password.", err)
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "Couldn't validate request.", err)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response{
		User:         result.User,
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
	})
}

func (h *Handler) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	type response struct {
		AccessToken string `json:"access_token"`
	}

	token, err := httpx.GetBearerToken(r.Header)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "Missing or malformed authorization header.", err)
		return
	}

	refreshResult, err := h.auth.Refresh(r.Context(), RefreshInput{RefreshToken: token})
	if err != nil {
		switch {
		case errors.Is(err, ErrRefreshTokenNotFound):
			httpx.WriteError(w, http.StatusUnauthorized, "Invalid refresh token.", err)
		case errors.Is(err, ErrExpiredToken):
			httpx.WriteError(w, http.StatusUnauthorized, "Refresh token expired.", err)
		case errors.Is(err, ErrRevokedToken):
			httpx.WriteError(w, http.StatusUnauthorized, "Refresh token revoked.", err)
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "Couldn't validate request.", err)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response(refreshResult))
}

func (h *Handler) RevokeHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := httpx.GetBearerToken(r.Header)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "Missing or malformed authorization header.", err)
		return
	}

	if err := h.auth.Revoke(r.Context(), RevokeInput{RefreshToken: refreshToken}); err != nil {
		switch {
		case errors.Is(err, ErrRefreshTokenNotFound):
			httpx.WriteError(w, http.StatusUnauthorized, "Invalid refresh token.", err)
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "Couldn't revoke token.", err)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
