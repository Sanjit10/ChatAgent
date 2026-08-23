package auth

import "github.com/Sanjit10/ChatServer/internal/store"

type Handler struct {
	auth *Service
}

func NewHandler(dbQueries *store.Queries, tokenSecret string) *Handler {
	return &Handler{
		auth: NewService(dbQueries, tokenSecret),
	}
}
