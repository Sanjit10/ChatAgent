package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/services/gateway"
	gatewaybroker "github.com/Sanjit10/ChatAgent/server/internal/services/gateway/broker"
	"github.com/Sanjit10/ChatAgent/server/internal/services/gateway/ws"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/httpx"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/runtime"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() (err error) {
	cfg, err := gateway.LoadConfig()
	if err != nil {
		return err
	}

	signalCtx, stop := runtime.SignalContext()
	defer stop()

	ctx, cancel := context.WithCancel(signalCtx)
	defer cancel()

	conn, err := rabbitmq.NewConnection(cfg.RabbitURL)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := conn.CloseDeadline(time.Now().Add(5 * time.Second)); !errors.Is(closeErr, amqp.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}()

	broker, err := gatewaybroker.NewGatewayBroker(conn)
	if err != nil {
		return err
	}

	hub := gateway.NewHub()
	service := gateway.NewService(hub, broker)
	wsHandler := ws.NewHandler(ctx, hub, service, cfg.JWTSecret, cfg.AllowedOrigins, broker.EnqueueReceipt)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wsHandler.ServeWS)
	publicServer := &http.Server{
		Addr:              cfg.PublicAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	tasks := []func(context.Context) error{
		func(runCtx context.Context) error {
			return broker.Run(runCtx, service.HandleFanout)
		},
		func(runCtx context.Context) error {
			return runtime.RunHTTPServer(runCtx, publicServer, cfg.TLSCertFile, cfg.TLSKeyFile)
		},
	}

	if cfg.InternalAddr != "" {
		internalMux := http.NewServeMux()
		internalMux.HandleFunc("GET /health", httpx.ReadinessHandler(broker.CheckReady))
		internalServer := &http.Server{
			Addr:              cfg.InternalAddr,
			Handler:           internalMux,
			ReadHeaderTimeout: 10 * time.Second,
		}
		tasks = append(tasks, func(runCtx context.Context) error {
			return runtime.RunHTTPServer(runCtx, internalServer, "", "")
		})
	}

	runErr := runtime.RunGroup(ctx, tasks...)
	hub.CloseAll()
	return errors.Join(runErr, broker.Close())
}
