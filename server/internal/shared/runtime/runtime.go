// Package runtime provides shared signal handling, database startup, HTTP server, and task-group lifecycle primitives.
package runtime

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func SignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

func OpenPostgres(ctx context.Context, databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

func RunHTTPServer(ctx context.Context, server *http.Server, tlsCertFile, tlsKeyFile string) error {
	serveErr := make(chan error, 1)
	go func() {
		var err error
		if tlsCertFile != "" && tlsKeyFile != "" {
			err = server.ListenAndServeTLS(tlsCertFile, tlsKeyFile)
		} else {
			err = server.ListenAndServe()
		}
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveErr <- err
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		shutdownErr := server.Shutdown(shutdownCtx)
		return errors.Join(shutdownErr, <-serveErr)
	}
}

// RunGroup runs all tasks concurrently, cancels the shared context when any task finishes
// or the parent context is cancelled, and returns the joined errors of all tasks.
func RunGroup(ctx context.Context, tasks ...func(context.Context) error) error {
	groupCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan error, len(tasks))
	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Add(1)
		go func(fn func(context.Context) error) {
			defer wg.Done()
			err := fn(groupCtx)
			cancel()
			results <- err
		}(task)
	}

	wg.Wait()
	close(results)

	var combined error
	for err := range results {
		combined = errors.Join(combined, err)
	}
	return combined
}
