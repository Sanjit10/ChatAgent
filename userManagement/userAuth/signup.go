package userauth

import (
	"encoding/json"
	"net/http"

	"github.com/Sanjit10/ChatServer/userManagement/internal/httpjson"
)

func (h *Handler) SignUpHandler(w http.ResponseWriter, r *http.Request) {

	// request response bodies
	type parameters struct {
		UserName string `json:"user_name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type response struct {
		User
	}

	// decode r.Body for params
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	if err := decoder.Decode(&params); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "Malformed Body.", err)
		return
	}

	user, err := h.auth.SignUp(r.Context(), SignUpInput{
		UserName: params.UserName,
		Email:    params.Email,
		Password: params.Password,
	})
	if err != nil {
		httpjson.WriteError(w, http.StatusInternalServerError, "Error creating user.", err)
		return
	}

	// respond with created user
	httpjson.WriteJSON(w, http.StatusCreated, response{User: user})
}
