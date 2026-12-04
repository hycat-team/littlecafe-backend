-- +goose Up
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS pickup_slot_id UUID,
    ADD COLUMN IF NOT EXISTS pickup_reservation_id UUID;

CREATE INDEX IF NOT EXISTS idx_orders_pickup_slot ON orders (pickup_slot_id);
CREATE INDEX IF NOT EXISTS idx_orders_pickup_reservation ON orders (pickup_reservation_id);

-- +goose Down
DROP INDEX IF EXISTS idx_orders_pickup_reservation;
DROP INDEX IF EXISTS idx_orders_pickup_slot;
ALTER TABLE orders
    DROP COLUMN IF EXISTS pickup_reservation_id,
    DROP COLUMN IF EXISTS pickup_slot_id;
