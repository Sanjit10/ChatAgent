package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/services/chatapi"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/runtime"
	_ "github.com/lib/pq"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() (err error) {
	cfg, err := chatapi.LoadConfig()
	if err != nil {
		return err
	}

	ctx, stop := runtime.SignalContext()
	defer stop()

	db, err := runtime.OpenPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	publicHandler, internalHandler := chatapi.NewHandlers(db, cfg.JWTSecret, cfg.AllowedOrigins)

	publicServer := &http.Server{
		Addr:              cfg.PublicAddr,
		Handler:           publicHandler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	internalServer := &http.Server{
		Addr:              cfg.InternalAddr,
		Handler:           internalHandler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return runtime.RunGroup(
		ctx,
		func(runCtx context.Context) error {
			return runtime.RunHTTPServer(runCtx, publicServer, cfg.TLSCertFile, cfg.TLSKeyFile)
		},
		func(runCtx context.Context) error {
			return runtime.RunHTTPServer(runCtx, internalServer, "", "")
		},
	)
}
