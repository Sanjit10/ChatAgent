package userauth

import (
	"errors"
	"net/http"

	"github.com/Sanjit10/ChatServer/userManagement/internal/httpjson"
)

func (h *Handler) RefreshHandler(w http.ResponseWriter, r *http.Request) {

	type response struct {
		AccessToken string `json:"access_token"`
	}

	token, err := httpjson.GetBearerToken(r.Header)
	if err != nil {
		httpjson.WriteError(w, http.StatusUnauthorized, "Missing or malformed authorization header.", err)
		return
	}

	refreshResult, err := h.auth.Refresh(r.Context(), RefreshInput{
		RefreshToken: token,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrRefreshTokenNotFound):
			httpjson.WriteError(w, http.StatusUnauthorized, "Invalid refresh token.", err)
		case errors.Is(err, ErrExpiredToken):
			httpjson.WriteError(w, http.StatusUnauthorized, "Refresh token expired.", err)
		case errors.Is(err, ErrRevokedToken):
			httpjson.WriteError(w, http.StatusUnauthorized, "Refresh token revoked.", err)
		default:
			httpjson.WriteError(w, http.StatusInternalServerError, "Couldn't validate request.", err)
		}
		return
	}
	httpjson.WriteJSON(w, http.StatusOK, response{
		AccessToken: refreshResult.AccessToken,
	})
}
