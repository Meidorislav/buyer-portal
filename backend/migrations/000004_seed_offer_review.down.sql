BEGIN;

DELETE FROM order_items USING orders
WHERE order_items.order_id = orders.id
  AND orders.number = '853935'
  AND order_items.line_number BETWEEN 1 AND 3;

DELETE FROM orders WHERE number = '853935';

ALTER TABLE orders ALTER COLUMN stage DROP DEFAULT;
ALTER TYPE order_stage RENAME TO order_stage_with_invoice_pending;

CREATE TYPE order_stage AS ENUM (
    'received',
    'matching',
    'offer_review',
    'invoice_issued',
    'invoice_paid',
    'awaiting_delivery',
    'delivered'
);

ALTER TABLE orders ALTER COLUMN stage TYPE order_stage USING stage::text::order_stage;
ALTER TABLE orders ALTER COLUMN stage SET DEFAULT 'received';
DROP TYPE order_stage_with_invoice_pending;

COMMIT;
