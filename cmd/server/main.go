package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"todoapp/internal/config"
	"todoapp/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := server.Run(ctx, config.Load(), logger); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
