package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"slices"

	auth "github.com/Sanjit10/ChatServer/internal/auth"
	"github.com/Sanjit10/ChatServer/internal/config"
	database "github.com/Sanjit10/ChatServer/internal/store"
	_ "github.com/lib/pq"
)

func setupAPIs(db *sql.DB, jwtSecret string, allowedOrigins []string) (http.Handler, http.Handler) {
	dbQueries := database.New(db)
	authHandler := auth.NewHandler(dbQueries, jwtSecret)

	publicMux := http.NewServeMux()
	publicMux.HandleFunc("POST /api/signup", authHandler.SignUpHandler)
	publicMux.HandleFunc("POST /api/login", authHandler.LoginHandler)
	publicMux.HandleFunc("POST /api/refresh", authHandler.RefreshHandler)
	publicMux.HandleFunc("POST /api/revoke", authHandler.RevokeHandler)

	privateMux := http.NewServeMux()
	privateMux.HandleFunc("GET /health", handlerReadiness)

	return withCORS(publicMux, allowedOrigins), privateMux
}

func withCORS(next http.Handler, allowedOrigins []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(allowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(http.StatusText(http.StatusOK))); err != nil {
		log.Printf("write readiness response: %v", err)
	}
}

func main() {
	appConfig, err := config.LoadUserManagement()
	if err != nil {
		log.Fatal(err)
	}

	// setup db engine
	db, err := sql.Open("postgres", appConfig.DatabaseURL)
	if err != nil {
		log.Fatal("Couldn't connect to db")
	}
	defer func() {
		_ = db.Close()
	}()

	// setupRoutes
	publicMux, privateMux := setupAPIs(db, appConfig.JWTSecret, appConfig.AllowedOrigins)

	// setup servers
	bctx := context.Background()
	runServers(publicMux, privateMux, appConfig, bctx)
}
