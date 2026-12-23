BEGIN;

ALTER TYPE order_stage ADD VALUE 'invoice_pending' BEFORE 'invoice_issued';

WITH demo_order AS (
    INSERT INTO orders (
        number, stage, payment_status, currency, payer_name,
        payer_inn, payer_kpp, payer_address, payer_email, created_at
    )
    VALUES (
        '853935', 'offer_review', 'unpaid', 'RUB', 'ООО Учебный покупатель',
        '0000000000', '000000000', 'Учебный адрес, дом 0', 'buyer@example.com',
        '2026-12-23 09:30:00+00'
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
        2, 'Тройник DN110 45°', 6,
        'Тройник ПВХ для наружной канализации DN110, 45°', 'DEMO-005', 98000
    ),
    (
        3, 'Заглушка DN110', 8,
        'Заглушка ПВХ для наружной канализации DN110', 'DEMO-007', 19000
    )
) AS item (line_number, client_name, quantity, supplier_name, supplier_sku, unit_price_kopecks);

COMMIT;
