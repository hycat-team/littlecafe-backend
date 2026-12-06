-- +goose Up
CREATE TABLE IF NOT EXISTS menu_items (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price BIGINT NOT NULL CHECK (price >= 0),
    status VARCHAR(16) NOT NULL,
    available BOOLEAN NOT NULL DEFAULT TRUE,
    published_at TIMESTAMPTZ,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT menu_items_status_check CHECK (status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED'))
);
CREATE INDEX IF NOT EXISTS idx_menu_items_status_created ON menu_items (status, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_menu_items_available ON menu_items (available);

CREATE TABLE IF NOT EXISTS branch_menu_overrides (
    id UUID PRIMARY KEY,
    menu_item_id UUID NOT NULL,
    branch_id UUID NOT NULL,
    price BIGINT NOT NULL CHECK (price >= 0),
    effective_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(16) NOT NULL,
    proposed_by UUID NOT NULL,
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    superseded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT branch_menu_overrides_status_check CHECK (status IN ('PROPOSED', 'APPROVED', 'REJECTED', 'SUPERSEDED'))
);
CREATE INDEX IF NOT EXISTS idx_branch_overrides_lookup ON branch_menu_overrides (menu_item_id, branch_id, status, effective_at DESC);

CREATE TABLE IF NOT EXISTS pickup_slots (
    id UUID PRIMARY KEY,
    branch_id UUID NOT NULL,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity >= 0),
    reserved INTEGER NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    status VARCHAR(16) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT pickup_slots_time_check CHECK (start_at < end_at),
    CONSTRAINT pickup_slots_capacity_check CHECK (reserved <= capacity),
    CONSTRAINT pickup_slots_status_check CHECK (status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED'))
);
CREATE INDEX IF NOT EXISTS idx_pickup_slots_branch_status ON pickup_slots (branch_id, status, start_at);

CREATE TABLE IF NOT EXISTS pickup_slot_reservations (
    id UUID PRIMARY KEY,
    slot_id UUID NOT NULL REFERENCES pickup_slots (id) ON DELETE CASCADE,
    order_id UUID NOT NULL,
    status VARCHAR(16) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    released_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT pickup_slot_reservations_status_check CHECK (status IN ('HELD', 'CONFIRMED', 'RELEASED', 'EXPIRED'))
);
CREATE INDEX IF NOT EXISTS idx_pickup_reservations_slot_status ON pickup_slot_reservations (slot_id, status);
CREATE INDEX IF NOT EXISTS idx_pickup_reservations_order ON pickup_slot_reservations (order_id, status);
CREATE INDEX IF NOT EXISTS idx_pickup_reservations_expires ON pickup_slot_reservations (expires_at) WHERE status = 'HELD';
CREATE UNIQUE INDEX IF NOT EXISTS uq_pickup_reservation_active_order ON pickup_slot_reservations (order_id) WHERE status IN ('HELD', 'CONFIRMED');

-- +goose Down
DROP TABLE IF EXISTS pickup_slot_reservations;
DROP TABLE IF EXISTS pickup_slots;
DROP TABLE IF EXISTS branch_menu_overrides;
DROP TABLE IF EXISTS menu_items;
