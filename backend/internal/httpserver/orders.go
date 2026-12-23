package httpserver

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Meidorislav/buyer-portal/backend/internal/orders"
)

type orderHandlers struct {
	repository *orders.Repository
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h orderHandlers) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.repository.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "list orders", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h orderHandlers) detail(w http.ResponseWriter, r *http.Request) {
	order, err := h.repository.FindByNumber(r.Context(), r.PathValue("number"))
	if errors.Is(err, orders.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "order not found"})
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "load order", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write JSON response", "error", err)
	}
}
