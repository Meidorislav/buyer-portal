package main

import (
	"log/slog"
	"os"

	"github.com/Meidorislav/buyer-portal/backend/internal/httpserver"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := httpserver.New(":" + port)
	slog.Info("starting HTTP server", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("HTTP server stopped", "error", err)
		os.Exit(1)
	}
}
