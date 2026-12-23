BEGIN;

WITH demo_order AS (
    INSERT INTO orders (
        number, stage, payment_status, currency, payer_name,
        payer_inn, payer_kpp, payer_address, payer_email
    )
    VALUES (
        '853933', 'matching', 'unpaid', 'RUB', 'ООО Учебный покупатель',
        '0000000000', '000000000', 'Учебный адрес, дом 0', 'buyer@example.com'
    )
    RETURNING id
)
INSERT INTO order_items (
    order_id, line_number, client_name, quantity, unit, status,
    supplier_name, supplier_sku, unit_price_kopecks, shipping_eta
)
SELECT demo_order.id, item.line_number, item.client_name, item.quantity, item.unit,
       item.status::order_item_status, item.supplier_name, item.supplier_sku,
       item.unit_price_kopecks, item.shipping_eta
FROM demo_order
CROSS JOIN (VALUES
    (
        1, 'Труба НПВХ для наружной канализации SN4 Ду110, 3 м', 8, 'шт.', 'matched',
        'Труба ПВХ Sinikon DN110×3,2 SN4, 3000 мм', 'DEMO-001', 203800,
        '2-3 рабочих дня после оплаты'
    ),
    (
        2, 'Труба НПВХ SN4 Ду110, 2 м', 32, 'шт.', 'matched',
        'Труба ПВХ для наружной канализации DN110 SN4, 2000 мм', 'DEMO-002', 90500,
        '2-3 рабочих дня после оплаты'
    ),
    (
        3, 'Отвод DN110 45°', 12, 'шт.', 'matched',
        'Отвод ПВХ для наружной канализации DN110, 45°', 'DEMO-003', 41000,
        '2-3 рабочих дня после оплаты'
    ),
    (
        4, 'Отвод DN110 87°', 10, 'шт.', 'matched',
        'Отвод ПВХ для наружной канализации DN110, 87°', 'DEMO-004', 45500,
        '2-3 рабочих дня после оплаты'
    ),
    (
        5, 'Тройник DN110 45°', 6, 'шт.', 'matched',
        'Тройник ПВХ для наружной канализации DN110, 45°', 'DEMO-005', 98000,
        '2-3 рабочих дня после оплаты'
    ),
    (
        6, 'Муфта DN110', 14, 'шт.', 'matched',
        'Муфта ПВХ соединительная для наружной канализации DN110', 'DEMO-006', 26500,
        '2-3 рабочих дня после оплаты'
    ),
    (
        7, 'Заглушка DN110', 8, 'шт.', 'matched',
        'Заглушка ПВХ для наружной канализации DN110', 'DEMO-007', 19000,
        '2-3 рабочих дня после оплаты'
    ),
    (
        8, 'Труба DN160, 3 м', 10, 'шт.', 'matched',
        'Труба ПВХ для наружной канализации DN160 SN4, 3000 мм', 'DEMO-008', 487000,
        '5-7 рабочих дней после оплаты'
    ),
    (
        9, 'Клапан обратный DN110', 2, 'шт.', 'matched',
        'Клапан обратный канализационный DN110', 'DEMO-009', 862100,
        '5-7 рабочих дней после оплаты'
    ),
    (
        10, 'Тройник DN160/110 45°', 4, 'шт.', 'pending',
        NULL, NULL, NULL, NULL
    )
) AS item (
    line_number, client_name, quantity, unit, status,
    supplier_name, supplier_sku, unit_price_kopecks, shipping_eta
);

-- The sample PDF is attached before the order reaches the invoice stage.
INSERT INTO invoices (order_id, number, amount_kopecks, file_key, is_training, issued_at)
SELECT id, 'DEMO-853933', 13178600, 'invoice-demo.pdf', true, NULL
FROM orders
WHERE number = '853933';

COMMIT;
