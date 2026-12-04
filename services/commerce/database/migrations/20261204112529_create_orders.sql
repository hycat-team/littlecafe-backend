-- +goose Up
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY,
    branch_id UUID NOT NULL,
    account_id UUID,
    service_mode VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL,
    subtotal BIGINT NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
    total BIGINT NOT NULL DEFAULT 0 CHECK (total >= 0),
    pickup_slot_start TIMESTAMPTZ,
    pickup_slot_end TIMESTAMPTZ,
    payment_method VARCHAR(16),
    payment_reference VARCHAR(128),
    paid_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    refund_requested_at TIMESTAMPTZ,
    refunded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT orders_service_mode_check CHECK (service_mode IN ('TABLE_SERVICE', 'COUNTER_COLLECTION', 'PRE_ORDER', 'WALK_IN')),
    CONSTRAINT orders_status_check CHECK (status IN ('PENDING_PAYMENT', 'PAID', 'PREPARING', 'SERVED', 'COMPLETED', 'CANCELLED', 'REFUNDED')),
    CONSTRAINT orders_payment_method_check CHECK (payment_method IS NULL OR payment_method IN ('WALLET', 'DIRECT_QR', 'CASH')),
    CONSTRAINT orders_pickup_slot_check CHECK (pickup_slot_start IS NULL OR pickup_slot_end IS NULL OR pickup_slot_start < pickup_slot_end)
);

CREATE INDEX IF NOT EXISTS idx_orders_branch_created ON orders (branch_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_orders_account_created ON orders (account_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_orders_status_created ON orders (status, created_at DESC);

CREATE TABLE IF NOT EXISTS order_lines (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    menu_item_id UUID NOT NULL,
    item_name_snapshot VARCHAR(255) NOT NULL,
    unit_price_snapshot BIGINT NOT NULL CHECK (unit_price_snapshot >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    line_total BIGINT NOT NULL CHECK (line_total >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_lines_order_id ON order_lines (order_id);

-- +goose Down
DROP TABLE IF EXISTS order_lines;
DROP TABLE IF EXISTS orders;
