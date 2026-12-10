package chatapi

import (
	"database/sql"
	"net/http"

	"github.com/Sanjit10/ChatAgent/server/internal/services/chatapi/auth"
	"github.com/Sanjit10/ChatAgent/server/internal/services/chatapi/channels"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/httpx"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
)

func NewHandlers(db *sql.DB, jwtSecret string, allowedOrigins []string) (publicHandler http.Handler, internalHandler http.Handler) {
	queries := store.New(db)

	authSvc := auth.NewService(auth.NewPostgresStore(queries), jwtSecret)
	authHandler := auth.NewHandler(authSvc)

	channelSvc := channels.NewService(channels.NewPostgresStore(queries))
	channelHandler := channels.NewHandler(channelSvc, jwtSecret)

	publicMux := http.NewServeMux()
	authHandler.RegisterRoutes(publicMux)
	channelHandler.RegisterRoutes(publicMux)

	internalMux := http.NewServeMux()
	internalMux.HandleFunc("GET /health", httpx.ReadinessHandler(db.PingContext))

	return httpx.WithCORS(publicMux, allowedOrigins), internalMux
}
