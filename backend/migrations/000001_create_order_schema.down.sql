BEGIN;

DROP TABLE invoices;
DROP TABLE order_items;
DROP TABLE orders;

DROP TYPE order_item_status;
DROP TYPE order_payment_status;
DROP TYPE order_stage;

COMMIT;
