BEGIN;

CREATE TYPE order_stage AS ENUM (
    'received',
    'matching',
    'offer_review',
    'invoice_issued',
    'invoice_paid',
    'awaiting_delivery',
    'delivered'
);

CREATE TYPE order_payment_status AS ENUM ('unpaid', 'paid');

CREATE TYPE order_item_status AS ENUM ('pending', 'matched');

CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    number TEXT NOT NULL UNIQUE,
    stage order_stage NOT NULL DEFAULT 'received',
    payment_status order_payment_status NOT NULL DEFAULT 'unpaid',
    currency CHAR(3) NOT NULL,
    payer_name TEXT NOT NULL,
    payer_inn TEXT NOT NULL,
    payer_kpp TEXT,
    payer_address TEXT NOT NULL,
    payer_email TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders (id),
    line_number INTEGER NOT NULL CHECK (line_number > 0),
    client_name TEXT NOT NULL,
    quantity NUMERIC(12, 3) NOT NULL CHECK (quantity > 0 AND quantity <> 'NaN'::numeric),
    unit TEXT NOT NULL,
    status order_item_status NOT NULL DEFAULT 'pending',
    supplier_name TEXT,
    supplier_sku TEXT,
    unit_price_kopecks BIGINT CHECK (unit_price_kopecks >= 0),
    shipping_eta TEXT,

    UNIQUE (order_id, line_number),
    CONSTRAINT order_items_offer_matches_status CHECK (
        (status = 'pending'
            AND supplier_name IS NULL
            AND supplier_sku IS NULL
            AND unit_price_kopecks IS NULL
            AND shipping_eta IS NULL)
        OR (status = 'matched'
            AND supplier_name IS NOT NULL
            AND unit_price_kopecks IS NOT NULL)
    )
);

CREATE TABLE invoices (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL UNIQUE REFERENCES orders (id),
    number TEXT NOT NULL,
    amount_kopecks BIGINT NOT NULL CHECK (amount_kopecks >= 0),
    file_key TEXT NOT NULL,
    is_training BOOLEAN NOT NULL,
    issued_at TIMESTAMPTZ
);

COMMIT;
