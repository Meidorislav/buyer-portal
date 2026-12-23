BEGIN;

DELETE FROM invoices USING orders
WHERE invoices.order_id = orders.id
  AND orders.number = '853933'
  AND invoices.number = 'DEMO-853933'
  AND invoices.is_training;

DELETE FROM order_items USING orders
WHERE order_items.order_id = orders.id
  AND orders.number = '853933'
  AND order_items.line_number BETWEEN 1 AND 10;

DELETE FROM orders WHERE number = '853933';

COMMIT;
