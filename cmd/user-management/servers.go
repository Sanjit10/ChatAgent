package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/Sanjit10/ChatServer/internal/config"
)

type ServerConfig struct {
	server *http.Server
	ctx    context.Context
	cancel context.CancelFunc
}

func (config *ServerConfig) shutDownServer(bctx context.Context) {
	<-config.ctx.Done()
	shutdownCtx, cancelCtx := context.WithTimeout(bctx, 5*time.Second)
	defer cancelCtx()
	if err := config.server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shut down server: %v", err)
	}
}

func runServers(
	publicMux http.Handler,
	privateMux http.Handler,
	appConfig config.UserManagement,
	bctx context.Context,
) {
	// err channel
	errChan := make(chan error, 2)

	// wait groups
	var wg sync.WaitGroup
	wg.Add(2)

	//New context
	ctx, cancel := context.WithCancel(bctx)

	// Serve publicAPI
	publicServer := &http.Server{
		Addr:    appConfig.PublicAddr,
		Handler: publicMux,
	}
	publicServerConfig := ServerConfig{
		server: publicServer,
		ctx:    ctx,
		cancel: cancel,
	}
	go func(serverConfig *ServerConfig, ch chan<- error) {
		defer wg.Done()
		if err := serverConfig.server.ListenAndServeTLS(
			appConfig.TLSCertFile,
			appConfig.TLSKeyFile,
		); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				log.Print("Error serving public endpoint:\n", err)
				ch <- err
			}
		}
	}(&publicServerConfig, errChan)
	go publicServerConfig.shutDownServer(bctx)

	// Serve privateAPI
	privateServer := &http.Server{
		Addr:    appConfig.InternalAddr,
		Handler: privateMux,
	}
	privateServerConfig := ServerConfig{
		server: privateServer,
		ctx:    ctx,
		cancel: cancel,
	}
	go func(serverConfig *ServerConfig, ch chan<- error) {
		defer wg.Done()
		if err := serverConfig.server.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				log.Print("Error serving private endpoint:\n", err)
				ch <- err
			}
		}
	}(&privateServerConfig, errChan)
	go privateServerConfig.shutDownServer(bctx)

	<-errChan
	cancel()
	wg.Wait()
	close(errChan)
}
