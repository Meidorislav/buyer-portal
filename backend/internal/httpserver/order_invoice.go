package httpserver

import (
	"bytes"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"time"

	"github.com/Meidorislav/buyer-portal/backend/internal/invoices"
	"github.com/Meidorislav/buyer-portal/backend/internal/orders"
)

func (h orderHandlers) invoice(w http.ResponseWriter, r *http.Request) {
	fileKey, document, err := h.repository.FindIssuedInvoiceFile(r.Context(), r.PathValue("number"))
	if errors.Is(err, orders.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "invoice not found"})
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "load invoice", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	if document == nil {
		document, err = invoices.ReadPDF(fileKey)
		if err != nil {
			slog.ErrorContext(r.Context(), "read invoice PDF", "file_key", fileKey, "error", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
			return
		}
	}

	filename := path.Base(fileKey)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	http.ServeContent(w, r, filename, time.Time{}, bytes.NewReader(document))
}
