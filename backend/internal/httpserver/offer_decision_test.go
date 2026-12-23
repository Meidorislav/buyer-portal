package httpserver_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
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
	}

	t.Run("approval prepares the invoice and consumes the offer", func(t *testing.T) {
		offer := createTestOffer(t, pool)
		path := "/api/v1/orders/" + offer.number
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
		want := orders.Summary{Number: offer.number, Stage: "invoice_pending", PaymentStatus: "unpaid"}
		if summary != want {
			t.Errorf("approve returned %+v, want %+v", summary, want)
		}
		order := getJSON[detail](t, handler, path, http.StatusOK)
		assertWorkflow(t, order.workflowResponse, []string{"created", "received", "matching", "offer_review"},
			"invoice_issued", nil)
		if order.Stage != "invoice_pending" || order.TotalIsPreliminary || order.TotalKopecks != "5000" {
			t.Errorf("approved order = %+v", order)
		}
		getJSON[map[string]string](t, handler, path+"/invoice", http.StatusNotFound)
		retry := postOfferDecision(t.Context(), handler, offer.number, `{"decision":"approve"}`)
		if retry.Code != http.StatusConflict {
			t.Errorf("repeated decision returned %d, want 409: %s", retry.Code, retry.Body)
		}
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
