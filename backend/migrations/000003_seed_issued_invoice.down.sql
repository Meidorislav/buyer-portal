BEGIN;

DELETE FROM invoices USING orders
WHERE invoices.order_id = orders.id
  AND orders.number = '853934'
  AND invoices.number = 'DEMO-853934'
  AND invoices.is_training;

DELETE FROM order_items USING orders
WHERE order_items.order_id = orders.id
  AND orders.number = '853934'
  AND order_items.line_number BETWEEN 1 AND 3;

DELETE FROM orders WHERE number = '853934';

COMMIT;
