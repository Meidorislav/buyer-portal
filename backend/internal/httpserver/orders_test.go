package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/Meidorislav/buyer-portal/backend/internal/httpserver"
	"github.com/Meidorislav/buyer-portal/backend/internal/orders"
	"github.com/jackc/pgx/v5/pgxpool"
)

func openOrdersTestAPI(t *testing.T) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to a PostgreSQL database with the project migrations applied")
	}
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("parse test database configuration: %v", err)
	}
	config.ConnConfig.ConnectTimeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("create test database pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	return pool, httpserver.New(":0", orders.NewRepository(pool)).Handler
}

func TestOrdersAPI(t *testing.T) {
	_, handler := openOrdersTestAPI(t)

	t.Run("list contains the demo order", func(t *testing.T) {
		type summary struct {
			Number        string `json:"number"`
			Stage         string `json:"stage"`
			PaymentStatus string `json:"paymentStatus"`
		}
		list := getJSON[[]summary](t, handler, "/api/v1/orders", http.StatusOK)
		for _, want := range []summary{
			{Number: "853933", Stage: "matching", PaymentStatus: "unpaid"},
			{Number: "853934", Stage: "invoice_issued", PaymentStatus: "unpaid"},
		} {
			if !slices.Contains(list, want) {
				t.Errorf("list = %+v, want an entry matching %+v", list, want)
			}
		}
	})

	t.Run("detail includes the provisional total and pending item", func(t *testing.T) {
		type detail struct {
			workflowResponse
			Number string `json:"number"`
			Payer  struct {
				INN string `json:"inn"`
			} `json:"payer"`
			ProcessedCount     int    `json:"processedCount"`
			TotalCount         int    `json:"totalCount"`
			TotalKopecks       int64  `json:"totalKopecks"`
			TotalIsPreliminary bool   `json:"totalIsPreliminary"`
			InvoiceURL         string `json:"invoiceUrl"`
			Items              []struct {
				LineNumber       int             `json:"lineNumber"`
				Status           string          `json:"status"`
				UnitPriceKopecks json.RawMessage `json:"unitPriceKopecks"`
				LineTotalKopecks json.RawMessage `json:"lineTotalKopecks"`
			} `json:"items"`
		}
		order := getJSON[detail](t, handler, "/api/v1/orders/853933", http.StatusOK)
		assertWorkflow(t, order.workflowResponse, []string{"created", "received"}, "offer_review", nil)
		if order.Number != "853933" || order.Payer.INN != "0000000000" {
			t.Errorf("order number = %q, payer INN = %q", order.Number, order.Payer.INN)
		}
		if order.ProcessedCount != 9 || order.TotalCount != 10 {
			t.Errorf("processed = %d, total = %d, want 9 of 10", order.ProcessedCount, order.TotalCount)
		}
		if order.TotalKopecks != 13178600 || !order.TotalIsPreliminary {
			t.Errorf("total = %d, preliminary = %t, want 13178600 and true", order.TotalKopecks, order.TotalIsPreliminary)
		}
		if order.InvoiceURL != "" {
			t.Errorf("order on matching stage has an invoice URL: %q", order.InvoiceURL)
		}
		if len(order.Items) != 10 {
			t.Fatalf("item count = %d, want 10", len(order.Items))
		}
		pending := order.Items[9]
		if pending.LineNumber != 10 || pending.Status != "pending" {
			t.Errorf("last item = %+v, want pending line 10", pending)
		}
		if string(pending.UnitPriceKopecks) != "null" || string(pending.LineTotalKopecks) != "null" {
			t.Errorf("pending item price = %s, total = %s, want null for both",
				pending.UnitPriceKopecks, pending.LineTotalKopecks)
		}
	})

	t.Run("issued invoice downloads as PDF", func(t *testing.T) {
		type detail struct {
			workflowResponse
			ProcessedCount     int    `json:"processedCount"`
			TotalCount         int    `json:"totalCount"`
			TotalKopecks       int64  `json:"totalKopecks"`
			TotalIsPreliminary bool   `json:"totalIsPreliminary"`
			InvoiceURL         string `json:"invoiceUrl"`
		}
		order := getJSON[detail](t, handler, "/api/v1/orders/853934", http.StatusOK)
		assertWorkflow(t, order.workflowResponse, []string{"created", "received", "matching", "offer_review", "invoice_pending"},
			"invoice_paid", []string{"download_invoice"})
		if order.ProcessedCount != 3 || order.TotalCount != 3 || order.TotalKopecks != 5018400 || order.TotalIsPreliminary {
			t.Errorf("issued order = %+v, want 3 matched items and a final total of 5018400", order)
		}
		if order.InvoiceURL != "/api/v1/orders/853934/invoice" {
			t.Fatalf("invoice URL = %q", order.InvoiceURL)
		}

		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, order.InvoiceURL, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("download returned %d: %s", recorder.Code, recorder.Body)
		}
		if got := recorder.Header().Get("Content-Type"); got != "application/pdf" {
			t.Errorf("download Content-Type = %q, want application/pdf", got)
		}
		disposition, parameters, err := mime.ParseMediaType(recorder.Header().Get("Content-Disposition"))
		if err != nil || disposition != "attachment" || parameters["filename"] != "invoice-demo-853934.pdf" {
			t.Errorf("unexpected Content-Disposition: %q", recorder.Header().Get("Content-Disposition"))
		}
		if !bytes.HasPrefix(recorder.Body.Bytes(), []byte("%PDF-")) {
			t.Error("download body is missing the PDF signature")
		}
	})

	t.Run("unissued and unknown invoices return 404", func(t *testing.T) {
		for _, number := range []string{"853933", "nonexistent"} {
			path := "/api/v1/orders/" + number + "/invoice"
			body := getJSON[map[string]string](t, handler, path, http.StatusNotFound)
			if body["error"] != "invoice not found" {
				t.Errorf("GET %s error = %q, want invoice not found", path, body["error"])
			}
		}
	})

	t.Run("unknown order returns 404", func(t *testing.T) {
		body := getJSON[map[string]string](t, handler, "/api/v1/orders/nonexistent", http.StatusNotFound)
		if body["error"] != "order not found" {
			t.Errorf("error response = %q, want %q", body["error"], "order not found")
		}
	})
}

type workflowResponse struct {
	CompletedStages  []string `json:"completedStages"`
	NextStage        *string  `json:"nextStage"`
	AvailableActions []string `json:"availableActions"`
}

func assertWorkflow(t *testing.T, workflow workflowResponse, completed []string, next string, actions []string) {
	t.Helper()
	if !slices.Equal(workflow.CompletedStages, completed) {
		t.Errorf("completedStages = %v, want %v", workflow.CompletedStages, completed)
	}
	if workflow.NextStage == nil || *workflow.NextStage != next {
		t.Errorf("nextStage mismatch, want %q", next)
	}
	if workflow.AvailableActions == nil || !slices.Equal(workflow.AvailableActions, actions) {
		t.Errorf("availableActions = %#v, want %v", workflow.AvailableActions, actions)
	}
}

func getJSON[T any](t *testing.T, handler http.Handler, path string, status int) T {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != status {
		t.Fatalf("GET %s returned %d, want %d: %s", path, recorder.Code, status, recorder.Body)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("GET %s Content-Type = %q, want application/json", path, got)
	}
	var body T
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode GET %s response: %v", path, err)
	}
	return body
}
