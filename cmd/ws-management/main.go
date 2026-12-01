package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sanjit10/ChatServer/internal/config"
	"github.com/Sanjit10/ChatServer/internal/gateway"
	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	"github.com/Sanjit10/ChatServer/internal/store"
	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() (err error) {
	appConfig, err := config.LoadWebSocket()
	if err != nil {
		return err
	}

	// Context root
	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// context with cancel
	ctx, cancel := context.WithCancel(signalCtx)
	defer cancel()

	// db conneciton
	db, err := sql.Open("postgres", appConfig.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	// context with timeout for db conneciton
	readyCtx, readyCancel := context.WithTimeout(ctx, 5*time.Second)
	err = db.PingContext(readyCtx)
	readyCancel()
	if err != nil {
		return err
	}

	// RabbitMQ connection
	conn, err := rabbitmq.NewConnection(appConfig.RabbitURL)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := conn.CloseDeadline(time.Now().Add(5 * time.Second)); !errors.Is(closeErr, amqp.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}()
	manager, err := gateway.NewManager(ctx, store.New(db), appConfig.JWTSecret, conn, appConfig.AllowedOrigins)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", manager.ServeWS)
	server := &http.Server{Addr: appConfig.Addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	finished := make(chan error, 2)
	go func() { finished <- manager.Run() }()
	go func() {
		err := server.ListenAndServeTLS(appConfig.TLSCertFile, appConfig.TLSKeyFile)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		finished <- err
	}()
	remaining := 2
	select {
	case err = <-finished:
		remaining--
	case <-ctx.Done():
	}
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = errors.Join(err, server.Shutdown(shutdownCtx))
	shutdownCancel()
	for range remaining {
		err = errors.Join(err, <-finished)
	}
	return errors.Join(err, manager.Close())
}
