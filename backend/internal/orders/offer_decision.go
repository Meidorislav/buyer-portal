package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const (
	approveOffer = "approve"
	rejectOffer  = "reject"
)

var (
	ErrInvalidOfferDecision = errors.New("invalid offer decision")
	ErrOfferNotReviewable   = errors.New("offer is not available for review")
)

type OfferDecision struct {
	Decision string  `json:"decision"`
	ItemIDs  []int64 `json:"itemIds"`
}

func (d OfferDecision) validate() error {
	switch d.Decision {
	case approveOffer:
		if len(d.ItemIDs) != 0 {
			return fmt.Errorf("%w: approval applies to the whole offer", ErrInvalidOfferDecision)
		}
	case rejectOffer:
		if len(d.ItemIDs) == 0 {
			return fmt.Errorf("%w: select at least one item to return for matching", ErrInvalidOfferDecision)
		}
		seen := make(map[int64]struct{}, len(d.ItemIDs))
		for _, id := range d.ItemIDs {
			if _, duplicate := seen[id]; id <= 0 || duplicate {
				return fmt.Errorf("%w: itemIds must contain unique positive IDs", ErrInvalidOfferDecision)
			}
			seen[id] = struct{}{}
		}
	default:
		return fmt.Errorf("%w: use approve or reject", ErrInvalidOfferDecision)
	}
	return nil
}

func (r *Repository) DecideOffer(ctx context.Context, number string, decision OfferDecision) (Summary, error) {
	if err := decision.validate(); err != nil {
		return Summary{}, err
	}

	var summary Summary
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var orderID int64
		var stage string
		err := tx.QueryRow(ctx, `
			SELECT id, stage FROM orders WHERE number = $1 FOR UPDATE`, number).Scan(&orderID, &stage)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock order: %w", err)
		}
		if stage != stageOfferReview && !(stage == stageInvoicePending && decision.Decision == approveOffer) {
			return ErrOfferNotReviewable
		}

		var complete bool
		var issuedInvoice bool
		err = tx.QueryRow(ctx, `
			SELECT count(*) > 0 AND bool_and(status = 'matched'),
			       EXISTS (SELECT 1 FROM invoices WHERE order_id = $1 AND issued_at IS NOT NULL)
			FROM (SELECT status FROM order_items WHERE order_id = $1 FOR UPDATE) AS items`, orderID).
			Scan(&complete, &issuedInvoice)
		if err != nil {
			return fmt.Errorf("check offer state: %w", err)
		}
		if !complete || issuedInvoice {
			return ErrOfferNotReviewable
		}

		nextStage := stageInvoiceIssued
		if decision.Decision == rejectOffer {
			if err := returnItemsForMatching(ctx, tx, orderID, decision.ItemIDs); err != nil {
				return err
			}
			nextStage = stageMatching
		} else if err := issueInvoice(ctx, tx, orderID, number); err != nil {
			return err
		}

		return tx.QueryRow(ctx, `
			UPDATE orders SET stage = $2 WHERE id = $1
			RETURNING number, stage, payment_status`, orderID, nextStage).
			Scan(&summary.Number, &summary.Stage, &summary.PaymentStatus)
	})
	if err != nil {
		return Summary{}, err
	}
	return summary, nil
}

func returnItemsForMatching(ctx context.Context, tx pgx.Tx, orderID int64, itemIDs []int64) error {
	result, err := tx.Exec(ctx, `
		UPDATE order_items
		SET status = 'pending', supplier_name = NULL, supplier_sku = NULL,
		    unit_price_kopecks = NULL, shipping_eta = NULL
		WHERE order_id = $1 AND id = ANY($2::bigint[])`, orderID, itemIDs)
	if err != nil {
		return fmt.Errorf("return items for matching: %w", err)
	}
	if result.RowsAffected() != int64(len(itemIDs)) {
		return fmt.Errorf("%w: selected items must belong to this order", ErrInvalidOfferDecision)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM invoices WHERE order_id = $1 AND issued_at IS NULL`, orderID); err != nil {
		return fmt.Errorf("discard outdated invoice draft: %w", err)
	}
	return nil
}
