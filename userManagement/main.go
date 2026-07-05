package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	redisdb "github.com/Sanjit10/ChatServer/redisDB"
	database "github.com/Sanjit10/ChatServer/sqlDB"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type App struct {
	dbQueries *database.Queries
	redisConn *redisdb.RedisConn
}

func setupAPIs(db *sql.DB, rdb *redisdb.RedisConn) (*http.ServeMux, *http.ServeMux) {
	dbQueries := database.New(db)
	app := App{
		dbQueries: dbQueries,
		redisConn: rdb,
	}

	publicMux := http.NewServeMux()
	publicMux.HandleFunc("POST /login", app.LoginHandler)

	privateMux := http.NewServeMux()
	privateMux.HandleFunc("GET /health", handlerReadiness)

	return publicMux, privateMux
}

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

func main() {
	// load env
	godotenv.Load()

	// setup db engine
	dbURL := os.Getenv("MUSAK_DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Couldn't connect to db")
	}
	defer db.Close()

	rdbConn := redisdb.ConnectToRdb()
	defer rdbConn.RdbClient.Conn().Close()

	// setupRoutes
	publicMux, privateMux := setupAPIs(db, rdbConn)

	// setup servers
	bctx := context.Background()
	runServers(publicMux, privateMux, bctx)
}
