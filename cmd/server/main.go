package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"todoapp/internal/db"
	"todoapp/internal/httpapi"
	"todoapp/internal/web"
)

func main() {
	addr := flag.String("addr", envString("TODO_ADDR", ":8080"), "HTTP listen address")
	dbPath := flag.String("db", envString("TODO_DB_PATH", filepath.Join("data", "todos.db")), "SQLite database path")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	store, err := db.Open(*dbPath)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	mux := http.NewServeMux()
	api := httpapi.New(store)
	api.Register(mux)
	mux.Handle("/", web.Handler())

	server := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.WithDevCORS(mux, envString("TODO_CORS_ORIGIN", "http://localhost:3000")),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("server started", "addr", *addr, "db", *dbPath)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown", "error", err)
		os.Exit(1)
	}
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
