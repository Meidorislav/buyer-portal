package httpserver

import (
	"net/http"
	"time"

	"github.com/Meidorislav/buyer-portal/backend/internal/orders"
)

func New(address string, repository *orders.Repository) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handlers := orderHandlers{repository: repository}
	mux.HandleFunc("GET /api/v1/orders", handlers.list)
	mux.HandleFunc("GET /api/v1/orders/{number}", handlers.detail)
	mux.HandleFunc("GET /api/v1/orders/{number}/invoice", handlers.invoice)
	mux.HandleFunc("POST /api/v1/orders/{number}/offer-decision", handlers.offerDecision)
	mux.Handle("POST /api/v1/demo/reset", http.NewCrossOriginProtection().Handler(http.HandlerFunc(handlers.resetDemo)))

	return &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
