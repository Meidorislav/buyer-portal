package orders

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/Meidorislav/buyer-portal/backend/internal/invoices"
	"github.com/jackc/pgx/v5"
)

func issueInvoice(ctx context.Context, tx pgx.Tx, orderID int64, number string) error {
	order, err := readOrderDetail(ctx, tx, number)
	if err != nil {
		return err
	}
	amount, err := order.TotalKopecks.Int64()
	if err != nil {
		return fmt.Errorf("invoice total exceeds supported amount: %w", err)
	}
	issuedAt := time.Now().UTC()
	invoice := invoices.Document{
		Number:       "DEMO-" + order.Number,
		OrderNumber:  order.Number,
		Currency:     order.Currency,
		IssuedAt:     issuedAt,
		PayerName:    order.Payer.Name,
		PayerINN:     order.Payer.INN,
		PayerKPP:     order.Payer.KPP,
		PayerAddress: order.Payer.Address,
		PayerEmail:   order.Payer.Email,
		TotalKopecks: amount,
	}
	for _, item := range order.Items {
		if item.SupplierName == nil || item.UnitPriceKopecks == nil || item.LineTotalKopecks == nil {
			return ErrOfferNotReviewable
		}
		lineTotal, err := item.LineTotalKopecks.Int64()
		if err != nil {
			return fmt.Errorf("invoice line total exceeds supported amount: %w", err)
		}
		invoice.Items = append(invoice.Items, invoices.DocumentItem{
			LineNumber:       item.LineNumber,
			Name:             *item.SupplierName,
			Quantity:         item.Quantity.String(),
			Unit:             item.Unit,
			UnitPriceKopecks: *item.UnitPriceKopecks,
			LineTotalKopecks: lineTotal,
		})
	}
	pdf, err := invoices.GeneratePDF(invoice)
	if err != nil {
		return fmt.Errorf("generate invoice PDF: %w", err)
	}
	fileKey := "invoice-demo-" + url.PathEscape(number) + ".pdf"
	result, err := tx.Exec(ctx, `
		INSERT INTO invoices (order_id, number, amount_kopecks, file_key, is_training, issued_at, pdf_content)
		VALUES ($1, $2, $3, $4, true, $5, $6)
		ON CONFLICT (order_id) DO UPDATE
		SET number = EXCLUDED.number, amount_kopecks = EXCLUDED.amount_kopecks,
		    file_key = EXCLUDED.file_key, is_training = EXCLUDED.is_training,
		    issued_at = EXCLUDED.issued_at, pdf_content = EXCLUDED.pdf_content
		WHERE invoices.issued_at IS NULL`, orderID, invoice.Number, amount, fileKey, issuedAt, pdf)
	if err != nil {
		return fmt.Errorf("save issued invoice: %w", err)
	}
	if result.RowsAffected() != 1 {
		return ErrOfferNotReviewable
	}
	return nil
}
