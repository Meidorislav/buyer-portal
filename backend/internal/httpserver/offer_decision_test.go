package httpserver_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Meidorislav/buyer-portal/backend/internal/orders"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestOfferDecisionAPI(t *testing.T) {
	pool, handler := openOrdersTestAPI(t)
	type detail struct {
		orders.Detail
		workflowResponse
		InvoiceURL string `json:"invoiceUrl"`
	}

	t.Run("approval issues a downloadable invoice and consumes the offer", func(t *testing.T) {
		offer := createTestOffer(t, pool)
		path := "/api/v1/orders/" + offer.number
		if _, err := pool.Exec(t.Context(), `INSERT INTO invoices (order_id, number, amount_kopecks, file_key, is_training)
			VALUES ($1, 'draft', 1, 'draft.pdf', true)`, offer.orderID); err != nil {
			t.Fatal(err)
		}
		initial := getJSON[detail](t, handler, path, http.StatusOK)
		assertWorkflow(t, initial.workflowResponse, []string{"created", "received", "matching"},
			"invoice_pending", []string{"approve_offer", "return_for_matching"})
		response := postOfferDecision(t.Context(), handler, offer.number, `{"decision":"approve"}`)
		if response.Code != http.StatusOK {
			t.Fatalf("approve returned %d: %s", response.Code, response.Body)
		}
		var summary orders.Summary
		if err := json.Unmarshal(response.Body.Bytes(), &summary); err != nil {
			t.Fatal(err)
		}
		want := orders.Summary{Number: offer.number, Stage: "invoice_issued", PaymentStatus: "unpaid"}
		if summary != want {
			t.Errorf("approve returned %+v, want %+v", summary, want)
		}
		order := getJSON[detail](t, handler, path, http.StatusOK)
		assertWorkflow(t, order.workflowResponse, []string{"created", "received", "matching", "offer_review", "invoice_pending"},
			"invoice_paid", []string{"download_invoice"})
		if order.Stage != "invoice_issued" || order.TotalIsPreliminary || order.TotalKopecks != "5000" {
			t.Errorf("approved order = %+v", order)
		}
		if order.InvoiceURL != path+"/invoice" {
			t.Fatalf("invoice URL = %q", order.InvoiceURL)
		}
		var invoiceNumber string
		var amount int64
		var issued, training bool
		var storedPDF []byte
		if err := pool.QueryRow(t.Context(), `SELECT number, amount_kopecks, issued_at IS NOT NULL, is_training, pdf_content
			FROM invoices WHERE order_id = $1`, offer.orderID).Scan(&invoiceNumber, &amount, &issued, &training, &storedPDF); err != nil {
			t.Fatal(err)
		}
		if invoiceNumber != "DEMO-"+offer.number || amount != 5000 || !issued || !training {
			t.Errorf("issued invoice = %q amount=%d issued=%t training=%t", invoiceNumber, amount, issued, training)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, order.InvoiceURL, nil))
		if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "application/pdf" {
			t.Fatalf("download returned %d, Content-Type %q", recorder.Code, recorder.Header().Get("Content-Type"))
		}
		disposition, params, err := mime.ParseMediaType(recorder.Header().Get("Content-Disposition"))
		if err != nil || disposition != "attachment" || params["filename"] != "invoice-demo-"+offer.number+".pdf" {
			t.Errorf("unexpected Content-Disposition: %q", recorder.Header().Get("Content-Disposition"))
		}
		if !bytes.HasPrefix(storedPDF, []byte("%PDF-")) || !bytes.Equal(recorder.Body.Bytes(), storedPDF) {
			t.Error("downloaded PDF differs from the stored document")
		}
		retry := postOfferDecision(t.Context(), handler, offer.number, `{"decision":"approve"}`)
		if retry.Code != http.StatusConflict {
			t.Errorf("repeated decision returned %d, want 409: %s", retry.Code, retry.Body)
		}
		var count int
		if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM invoices WHERE order_id = $1`, offer.orderID).Scan(&count); err != nil || count != 1 {
			t.Errorf("invoice count = %d, err = %v", count, err)
		}
	})

	t.Run("previously approved order can finish invoicing", func(t *testing.T) {
		offer := createTestOffer(t, pool)
		if _, err := pool.Exec(t.Context(), `UPDATE orders SET stage = 'invoice_pending' WHERE id = $1`, offer.orderID); err != nil {
			t.Fatal(err)
		}
		initial := getJSON[detail](t, handler, "/api/v1/orders/"+offer.number, http.StatusOK)
		assertWorkflow(t, initial.workflowResponse, []string{"created", "received", "matching", "offer_review"},
			"invoice_issued", []string{"issue_invoice"})
		for _, decision := range []struct {
			body   string
			status int
		}{
			{rejectBody(offer.firstItemID), http.StatusConflict},
			{`{"decision":"approve"}`, http.StatusOK},
		} {
			response := postOfferDecision(t.Context(), handler, offer.number, decision.body)
			if response.Code != decision.status {
				t.Fatalf("decision returned %d, want %d: %s", response.Code, decision.status, response.Body)
			}
		}
		order := getJSON[detail](t, handler, "/api/v1/orders/"+offer.number, http.StatusOK)
		if order.Stage != "invoice_issued" || order.InvoiceURL == "" {
			t.Errorf("approved order = %+v", order)
		}
	})

	t.Run("invoice creation failure leaves offer review unchanged", func(t *testing.T) {
		offer := createTestOffer(t, pool)
		if _, err := pool.Exec(t.Context(), `UPDATE order_items SET unit_price_kopecks = 9223372036854775807 WHERE id = $1`, offer.firstItemID); err != nil {
			t.Fatal(err)
		}
		response := postOfferDecision(t.Context(), handler, offer.number, `{"decision":"approve"}`)
		if response.Code != http.StatusInternalServerError {
			t.Fatalf("approval returned %d, want 500: %s", response.Code, response.Body)
		}
		order := getJSON[detail](t, handler, "/api/v1/orders/"+offer.number, http.StatusOK)
		if order.Stage != "offer_review" || order.InvoiceURL != "" {
			t.Errorf("offer changed after failed invoice creation: %+v", order)
		}
		getJSON[map[string]string](t, handler, "/api/v1/orders/"+offer.number+"/invoice", http.StatusNotFound)
	})

	t.Run("return clears only selected items and drops the stale invoice draft", func(t *testing.T) {
		offer := createTestOffer(t, pool)
		if _, err := pool.Exec(t.Context(), `
			INSERT INTO invoices (order_id, number, amount_kopecks, file_key, is_training)
			VALUES ($1, 'draft', 5000, 'draft.pdf', true)`, offer.orderID); err != nil {
			t.Fatal(err)
		}
		response := postOfferDecision(t.Context(), handler, offer.number, rejectBody(offer.firstItemID))
		if response.Code != http.StatusOK {
			t.Fatalf("reject returned %d: %s", response.Code, response.Body)
		}
		order := getJSON[detail](t, handler, "/api/v1/orders/"+offer.number, http.StatusOK)
		assertWorkflow(t, order.workflowResponse, []string{"created", "received"}, "offer_review", nil)
		if order.Stage != "matching" || order.ProcessedCount != 1 || order.TotalKopecks != "3000" || len(order.Items) != 2 {
			t.Fatalf("order returned for matching = %+v", order)
		}
		returned, retained := order.Items[0], order.Items[1]
		if returned.Status != "pending" || returned.SupplierName != nil || returned.SupplierSKU != nil ||
			returned.UnitPriceKopecks != nil || returned.LineTotalKopecks != nil || returned.ShippingETA != nil {
			t.Errorf("proposal fields remained on returned item: %+v", returned)
		}
		if retained.Status != "matched" || retained.UnitPriceKopecks == nil || *retained.UnitPriceKopecks != 1000 {
			t.Errorf("other item changed: %+v", retained)
		}
		var hasDraft bool
		if err := pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM invoices WHERE order_id = $1)`, offer.orderID).Scan(&hasDraft); err != nil {
			t.Fatal(err)
		}
		if hasDraft {
			t.Error("outdated invoice draft still exists")
		}
	})

	t.Run("a foreign item rolls back the entire decision", func(t *testing.T) {
		offer := createTestOffer(t, pool)
		other := createTestOffer(t, pool)
		body := fmt.Sprintf(`{"decision":"reject","itemIds":[%d,%d]}`, offer.firstItemID, other.firstItemID)
		response := postOfferDecision(t.Context(), handler, offer.number, body)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("reject returned %d, want 400: %s", response.Code, response.Body)
		}
		for _, number := range []string{offer.number, other.number} {
			order := getJSON[orders.Detail](t, handler, "/api/v1/orders/"+number, http.StatusOK)
			if order.Stage != "offer_review" || order.ProcessedCount != 2 || order.TotalKopecks != "5000" {
				t.Errorf("invalid decision changed order: %+v", order)
			}
		}
	})

	t.Run("concurrent decisions yield one success", func(t *testing.T) {
		offer := createTestOffer(t, pool)
		start := make(chan struct{})
		statuses := make(chan int, 2)
		for _, body := range []string{`{"decision":"approve"}`, rejectBody(offer.firstItemID)} {
			go func() {
				<-start
				statuses <- postOfferDecision(t.Context(), handler, offer.number, body).Code
			}()
		}
		close(start)
		got := []int{<-statuses, <-statuses}
		slices.Sort(got)
		if !slices.Equal(got, []int{http.StatusOK, http.StatusConflict}) {
			t.Errorf("concurrent decisions returned %v, want 200 and 409", got)
		}
	})

	t.Run("invalid payloads are rejected", func(t *testing.T) {
		for _, body := range []string{
			`{"decision":"unknown"}`,
			`{"decision":"approve","itemIds":[1]}`,
			`{"decision":"reject","itemIds":[]}`,
			`{"decision":"reject","itemIds":[1,1]}`,
			`{"decision":"approve"} {}`,
		} {
			response := postOfferDecision(t.Context(), handler, "nonexistent", body)
			if response.Code != http.StatusBadRequest {
				t.Errorf("POST %s returned %d, want 400: %s", body, response.Code, response.Body)
			}
		}
		response := postOfferDecision(t.Context(), handler, "nonexistent", `{"decision":"approve"}`)
		if response.Code != http.StatusNotFound {
			t.Errorf("unknown order returned %d, want 404: %s", response.Code, response.Body)
		}
	})
}

func postOfferDecision(ctx context.Context, handler http.Handler, number, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/orders/"+number+"/offer-decision", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, request)
	return recorder
}

func rejectBody(itemID int64) string {
	return fmt.Sprintf(`{"decision":"reject","itemIds":[%d]}`, itemID)
}

type testOffer struct {
	number      string
	orderID     int64
	firstItemID int64
}

func createTestOffer(t *testing.T, pool *pgxpool.Pool) testOffer {
	t.Helper()
	offer := testOffer{number: "offer-test-" + rand.Text()}
	err := pool.QueryRow(t.Context(), `
		WITH test_order AS (
		    INSERT INTO orders (number, stage, currency, payer_name, payer_inn, payer_address)
		    VALUES ($1, 'offer_review', 'RUB', 'Test buyer', '0000000000', 'Test address')
		    RETURNING id
		), test_items AS (
		    INSERT INTO order_items (order_id, line_number, client_name, quantity, unit, status,
		                             supplier_name, supplier_sku, unit_price_kopecks, shipping_eta)
		    SELECT test_order.id, line_number, 'Requested item', quantity, 'pcs', 'matched',
		           'Offered item', 'DEMO', 1000, 'Tomorrow'
		    FROM test_order CROSS JOIN (VALUES (1, 2), (2, 3)) AS item(line_number, quantity)
		    RETURNING order_id, id, line_number
		)
		SELECT order_id, id FROM test_items WHERE line_number = 1`, offer.number).
		Scan(&offer.orderID, &offer.firstItemID)
	if err != nil {
		t.Fatalf("create test offer: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			for _, sql := range []string{
				`DELETE FROM invoices WHERE order_id = $1`,
				`DELETE FROM order_items WHERE order_id = $1`,
				`DELETE FROM orders WHERE id = $1`,
			} {
				if _, err := tx.Exec(ctx, sql, offer.orderID); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Errorf("remove test offer: %v", err)
		}
	})
	return offer
}
