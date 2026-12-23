package main

import (
	"log/slog"
	"os"

	"github.com/Meidorislav/buyer-portal/backend/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		slog.Error("buyer portal stopped", "error", err)
		os.Exit(1)
	}
}
