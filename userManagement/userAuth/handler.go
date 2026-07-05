package userauth

import "github.com/Sanjit10/ChatServer/sqlDB"

type Handler struct {
	auth *Service
}

func NewHandler(dbQueries *sqlDB.Queries) *Handler {
	return &Handler{
		auth: NewService(dbQueries),
	}
}
