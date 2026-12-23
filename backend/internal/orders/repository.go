package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("order not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) List(ctx context.Context) ([]Summary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT number, stage, payment_status
		FROM orders
		ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Summary])
}

func (r *Repository) FindByNumber(ctx context.Context, number string) (Detail, error) {
	var detail Detail
	// Read the order and its positions from the same snapshot.
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, r.pool, options, func(tx pgx.Tx) error {
		var err error
		detail, err = readOrderDetail(ctx, tx, number)
		return err
	})
	if err != nil {
		return Detail{}, err
	}
	return detail, nil
}

func readOrderDetail(ctx context.Context, tx pgx.Tx, number string) (Detail, error) {
	var detail Detail
	var id int64
	err := tx.QueryRow(ctx, `
		SELECT o.id, o.number, o.stage, o.payment_status, o.currency,
		       o.payer_name, o.payer_inn, o.payer_kpp, o.payer_address, o.payer_email,
		       progress.processed_count, progress.total_count, progress.total_kopecks,
		       (o.stage IN ('received', 'matching', 'offer_review')
		           OR progress.processed_count < progress.total_count) AS total_is_preliminary,
		       EXISTS (
		           SELECT 1 FROM invoices i WHERE i.order_id = o.id AND i.issued_at IS NOT NULL
		       ) AS has_issued_invoice
		FROM orders o
		CROSS JOIN LATERAL (
		    SELECT count(*) FILTER (WHERE status = 'matched') AS processed_count,
		           count(*) AS total_count,
		           coalesce(sum(round(quantity * unit_price_kopecks)), 0)::text AS total_kopecks
		    FROM order_items
		    WHERE order_id = o.id
		) AS progress
		WHERE o.number = $1`, number).Scan(
		&id, &detail.Number, &detail.Stage, &detail.PaymentStatus, &detail.Currency,
		&detail.Payer.Name, &detail.Payer.INN, &detail.Payer.KPP, &detail.Payer.Address, &detail.Payer.Email,
		&detail.ProcessedCount, &detail.TotalCount, &detail.TotalKopecks, &detail.TotalIsPreliminary,
		&detail.HasIssuedInvoice,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, ErrNotFound
	}
	if err != nil {
		return Detail{}, fmt.Errorf("read order: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT id, line_number, client_name, quantity::text AS quantity, unit, status,
		       supplier_name, supplier_sku, unit_price_kopecks,
		       round(quantity * unit_price_kopecks)::text AS line_total_kopecks, shipping_eta
		FROM order_items
		WHERE order_id = $1
		ORDER BY line_number`, id)
	if err != nil {
		return Detail{}, fmt.Errorf("query order items: %w", err)
	}
	detail.Items, err = pgx.CollectRows(rows, pgx.RowToStructByName[Item])
	if err != nil {
		return Detail{}, fmt.Errorf("read order items: %w", err)
	}
	return detail, nil
}

func (r *Repository) FindIssuedInvoiceFile(ctx context.Context, number string) (string, []byte, error) {
	var fileKey string
	var document []byte
	err := r.pool.QueryRow(ctx, `
		SELECT i.file_key, i.pdf_content
		FROM invoices i
		JOIN orders o ON o.id = i.order_id
		WHERE o.number = $1 AND i.issued_at IS NOT NULL`, number).Scan(&fileKey, &document)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrNotFound
	}
	return fileKey, document, err
}
