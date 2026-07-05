package userauth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sanjit10/ChatServer/userManagement/internal/httpjson"
)

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {

	// request response bodies
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type response struct {
		User
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}

	// decode request body
	params := parameters{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "Bad request body.", err)
		return
	}

	result, err := h.auth.Login(r.Context(), LoginInput{
		Email:    params.Email,
		Password: params.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			httpjson.WriteError(w, http.StatusNotFound, "User not found.", err)
		case errors.Is(err, ErrInvalidPassword):
			httpjson.WriteError(w, http.StatusUnauthorized, "Wrong password.", err)
		default:
			httpjson.WriteError(w, http.StatusInternalServerError, "Couldn't validate request.", err)
		}
		return
	}

	// Build response
	resp := response{
		User:         result.User,
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
	}
	httpjson.WriteJSON(w, http.StatusOK, resp)
}
