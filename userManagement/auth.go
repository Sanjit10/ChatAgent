package main

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/Sanjit10/ChatServer/sqlDB"
	"github.com/Sanjit10/ChatServer/userManagement/internal"
	"github.com/google/uuid"
)

type User struct {
	UserID    uuid.UUID `json:"user_id"`
	UserName  string    `json:"user_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (app *App) LoginHandler(w http.ResponseWriter, r *http.Request) {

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
		internal.RespondWithError(w, http.StatusBadRequest, "Bad request body.", err)
		return
	}

	// compare password hash
	user, err := app.dbQueries.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		internal.RespondWithError(w, http.StatusNotFound, "User not found.", err)
		return
	}
	match, err := internal.CompareHash(params.Password, user.PasswordHash)
	if err != nil {
		internal.RespondWithError(w, http.StatusInternalServerError, "Couldn't validate request.", err)
		return
	}
	if !match {
		internal.RespondWithError(w, http.StatusUnauthorized, "Wrong password.", err)
		return
	}

	// Get Tokens
	jwtSecret := os.Getenv("JWT_TOKEN")
	accessToken, err := internal.MakeJWT(user.UserID, jwtSecret)
	if err != nil {
		internal.RespondWithError(w, http.StatusInternalServerError, "Couldn't validate request.", err)
		return
	}
	refreshToken := internal.MakeRefreshToken()
	token, err := app.dbQueries.CreateRefreshToken(r.Context(), sqlDB.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.UserID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		internal.RespondWithError(w, http.StatusInternalServerError, "Couldn't create token.", err)
		return
	}

	// Build resposne
	resp := response{
		User: User{
			UserID:    user.UserID,
			UserName:  user.UserName,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
		AccessToken:  accessToken,
		RefreshToken: token.Token,
	}
	internal.RespondWithJSON(w, http.StatusOK, resp)
}

func (app *App) SignUpHandler(w http.ResponseWriter, r *http.Request) {

	// request resposne bodies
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
		internal.RespondWithError(w, http.StatusBadRequest, "Malformed Body.", err)
		return
	}

	// hash password
	hash, err := internal.HashPassword(params.Password)
	if err != nil {
		internal.RespondWithError(w, http.StatusInternalServerError, "Hashing error.", err)
		return
	}

	// create the user
	user, err := app.dbQueries.CreateUser(r.Context(), sqlDB.CreateUserParams{
		UserName:     params.UserName,
		Email:        params.Email,
		PasswordHash: hash,
	})
	if err != nil {
		internal.RespondWithError(w, http.StatusInternalServerError, "Error creating user.", err)
		return
	}

	// respond with created user
	responseUser := User{
		UserID:    user.UserID,
		UserName:  user.UserName,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
	internal.RespondWithJSON(w, http.StatusAccepted, response{User: responseUser})
}
