package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Meidorislav/buyer-portal/backend/internal/httpserver"
	"github.com/Meidorislav/buyer-portal/backend/internal/orders"
	"github.com/Meidorislav/buyer-portal/backend/internal/postgres"
)

func Run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	slog.Info("connected to PostgreSQL")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := httpserver.New(":"+port, orders.NewRepository(pool))
	serverErr := make(chan error, 1)
	slog.Info("starting HTTP server", "address", server.Addr)
	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
