BEGIN;

WITH demo_order AS (
    INSERT INTO orders (
        number, stage, payment_status, currency, payer_name,
        payer_inn, payer_kpp, payer_address, payer_email, created_at
    )
    VALUES (
        '853934', 'invoice_issued', 'unpaid', 'RUB', 'ООО Учебный покупатель',
        '0000000000', '000000000', 'Учебный адрес, дом 0', 'buyer@example.com',
        '2026-12-23 08:30:00+00'
    )
    RETURNING id
)
INSERT INTO order_items (
    order_id, line_number, client_name, quantity, unit, status,
    supplier_name, supplier_sku, unit_price_kopecks, shipping_eta
)
SELECT demo_order.id, item.line_number, item.client_name, item.quantity, 'шт.', 'matched',
       item.supplier_name, item.supplier_sku, item.unit_price_kopecks, '2-3 рабочих дня после оплаты'
FROM demo_order
CROSS JOIN (VALUES
    (
        1, 'Труба НПВХ для наружной канализации SN4 Ду110, 3 м', 8,
        'Труба ПВХ Sinikon DN110×3,2 SN4, 3000 мм', 'DEMO-001', 203800
    ),
    (
        2, 'Труба НПВХ SN4 Ду110, 2 м', 32,
        'Труба ПВХ для наружной канализации DN110 SN4, 2000 мм', 'DEMO-002', 90500
    ),
    (
        3, 'Отвод DN110 45°', 12,
        'Отвод ПВХ для наружной канализации DN110, 45°', 'DEMO-003', 41000
    )
) AS item (line_number, client_name, quantity, supplier_name, supplier_sku, unit_price_kopecks);

INSERT INTO invoices (order_id, number, amount_kopecks, file_key, is_training, issued_at)
SELECT id, 'DEMO-853934', 5018400, 'invoice-demo-853934.pdf', true, '2026-12-23 09:00:00+00'
FROM orders
WHERE number = '853934';

COMMIT;
