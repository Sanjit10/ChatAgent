package userauth

import (
	"errors"
	"net/http"

	"github.com/Sanjit10/ChatServer/userManagement/internal/httpjson"
)

func (h *Handler) RevokeHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := httpjson.GetBearerToken(r.Header)
	if err != nil {
		httpjson.WriteError(w, http.StatusUnauthorized, "Missing or malformed authorization header.", err)
		return
	}

	err = h.auth.Revoke(r.Context(), RevokeInput{
		RefreshToken: refreshToken,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrRefreshTokenNotFound):
			httpjson.WriteError(w, http.StatusUnauthorized, "Invalid refresh token.", err)
		default:
			httpjson.WriteError(w, http.StatusInternalServerError, "Couldn't revoke token.", err)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
