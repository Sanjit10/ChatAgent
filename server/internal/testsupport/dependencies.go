//go:build integration

// Package testsupport provisions dependencies owned by one integration test.
package testsupport

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

func dockerOutput(t *testing.T, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "docker", args...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(output))
}

func container(t *testing.T, role string, args ...string) string {
	t.Helper()
	dockerOutput(t, "info", "--format", "{{.ServerVersion}}")
	name := "chatserver-test-" + role + "-" + rand.Text()
	t.Logf("owned test container: %s", name)
	// shortcut: process kills bypass t.Cleanup; use runner-level teardown if required.
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		output, err := exec.CommandContext(ctx, "docker", "rm", "--force", "--volumes", name).CombinedOutput()
		if err != nil && !strings.Contains(string(output), "No such container") {
			t.Errorf("remove owned test container %s: %v\n%s", name, err, output)
		}
	})
	create := append([]string{"create", "--quiet", "--name", name}, args...)
	dockerOutput(t, create...)
	dockerOutput(t, "start", name)
	return name
}

func RabbitMQ(t *testing.T) string {
	t.Helper()
	name := container(t, "rabbitmq",
		"--publish", "127.0.0.1::5672", "--tmpfs", "/var/lib/rabbitmq",
		"--env", "RABBITMQ_DEFAULT_USER=chatserver-test", "--env", "RABBITMQ_DEFAULT_PASS=chatserver-test",
		"rabbitmq:3.13-management",
	)
	url := "amqp://chatserver-test:chatserver-test@" + dockerOutput(t, "port", name, "5672/tcp") + "/"
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		connection, err := amqp.DialConfig(url, amqp.Config{Dial: amqp.DefaultDial(time.Second)})
		if err == nil {
			if err := connection.CloseDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			return url
		}
		select {
		case <-ctx.Done():
			t.Fatalf("broker readiness failed: %v\n%s", err, dockerOutput(t, "logs", name))
		case <-ticker.C:
		}
	}
}

func Postgres(t *testing.T) *sql.DB {
	t.Helper()
	name := container(t, "postgres",
		"--publish", "127.0.0.1::5432", "--tmpfs", "/var/lib/postgresql/data",
		"--env", "POSTGRES_USER=chatserver_test", "--env", "POSTGRES_PASSWORD=chatserver_test",
		"--env", "POSTGRES_DB=chatserver_test", "postgres:16-alpine",
	)
	url := "postgres://chatserver_test:chatserver_test@" + dockerOutput(t, "port", name, "5432/tcp") + "/chatserver_test?sslmode=disable"
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		pingCtx, pingCancel := context.WithTimeout(ctx, time.Second)
		err := db.PingContext(pingCtx)
		pingCancel()
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("database readiness failed: %v\n%s", err, dockerOutput(t, "logs", name))
		case <-ticker.C:
		}
	}
	paths, err := filepath.Glob(filepath.Join(RepositoryRoot(t), "db", "migrations", "*.sql"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("find migrations: %v", err)
	}
	for _, path := range paths {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.SplitN(string(body), "-- +goose Down", 2)[0]
		if _, err := db.ExecContext(ctx, up); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(path), err)
		}
	}
	return db
}

func RepositoryRoot(t *testing.T) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			t.Fatal("could not locate repository root")
		}
		directory = parent
	}
}
