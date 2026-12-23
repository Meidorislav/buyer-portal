BEGIN;

-- Restore generated, unpaid invoices to the previous application's preparation stage.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM invoices i JOIN orders o ON o.id = i.order_id
        WHERE i.pdf_content IS NOT NULL
          AND (o.stage <> 'invoice_issued' OR o.payment_status <> 'unpaid')
    ) THEN
        RAISE EXCEPTION 'Cannot remove generated PDFs for orders that have progressed past invoicing';
    END IF;
END $$;

UPDATE orders SET stage = 'invoice_pending'
WHERE id IN (SELECT order_id FROM invoices WHERE pdf_content IS NOT NULL);

UPDATE invoices SET issued_at = NULL WHERE pdf_content IS NOT NULL;
ALTER TABLE invoices DROP COLUMN pdf_content;

COMMIT;
