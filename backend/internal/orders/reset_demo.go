package orders

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ResetDemo restores the only interactive order from 000004_seed_offer_review.
// Keep item IDs stable and serialize with DecideOffer by updating the order first.
func (r *Repository) ResetDemo(ctx context.Context) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `
			UPDATE orders SET stage = 'offer_review', payment_status = 'unpaid'
			WHERE number = '853935' AND payer_email = 'buyer@example.com'
			RETURNING id`).Scan(&id)
		if err != nil {
			return fmt.Errorf("reset demo order: %w", err)
		}

		result, err := tx.Exec(ctx, `
			UPDATE order_items AS item
			SET status = 'matched', supplier_name = offer.name, supplier_sku = offer.sku,
			    unit_price_kopecks = offer.price, shipping_eta = '2-3 рабочих дня после оплаты'
			FROM (VALUES
				(1, 'Труба ПВХ Sinikon DN110×3,2 SN4, 3000 мм', 'DEMO-001', 203800),
				(2, 'Тройник ПВХ для наружной канализации DN110, 45°', 'DEMO-005', 98000),
				(3, 'Заглушка ПВХ для наружной канализации DN110', 'DEMO-007', 19000)
			) AS offer(line, name, sku, price)
			WHERE item.order_id = $1 AND item.line_number = offer.line`, id)
		if err != nil {
			return fmt.Errorf("reset demo items: %w", err)
		}
		if result.RowsAffected() != 3 {
			return fmt.Errorf("incomplete demo order: restored %d items", result.RowsAffected())
		}
		_, err = tx.Exec(ctx, `DELETE FROM invoices WHERE order_id = $1 AND is_training`, id)
		return err
	})
}
