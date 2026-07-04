package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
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
	config.server.Shutdown(shutdownCtx)
}

func runServers(
	publicMux *http.ServeMux,
	privateMux *http.ServeMux,
	bctx context.Context,
) {
	// err channel
	errChan := make(chan error, 2)

	// wait groups
	var wg sync.WaitGroup
	wg.Add(2)

	//New context
	ctx, cancel := context.WithCancel(bctx)
	defer cancel()

	// Serve publicAPI
	publicServer := &http.Server{
		Addr:    os.Getenv("EXTERNAL_USR_MGMT_PROT"),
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
			"./secrets/server.crt",
			"./secrets/server.key",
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
		Addr:    os.Getenv("INTERNAL_USR_MGMT_PROT"),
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
	wg.Wait()
	close(errChan)
}
