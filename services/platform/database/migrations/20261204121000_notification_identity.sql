-- +goose Up
CREATE SCHEMA IF NOT EXISTS notification;

CREATE TABLE IF NOT EXISTS notification.notifications (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    message_id UUID NOT NULL,
    registration_id UUID,
    account_id UUID,
    invite_id UUID,
    channel TEXT NOT NULL,
    template TEXT NOT NULL,
    locale TEXT NOT NULL,
    status TEXT NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    sent_at TIMESTAMPTZ,
    CONSTRAINT chk_notifications_channel CHECK (channel IN ('EMAIL')),
    CONSTRAINT chk_notifications_locale CHECK (locale IN ('vi', 'en')),
    CONSTRAINT chk_notifications_status CHECK (status IN ('PENDING', 'SENT', 'FAILED', 'SKIPPED'))
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_notifications_message_id
    ON notification.notifications (message_id);
CREATE INDEX IF NOT EXISTS idx_notifications_status_created_at
    ON notification.notifications (status, created_at);

CREATE TABLE IF NOT EXISTS notification.delivery_attempts (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notification_id UUID NOT NULL REFERENCES notification.notifications (id),
    attempt_no INTEGER NOT NULL,
    provider TEXT NOT NULL,
    provider_message_id TEXT,
    status TEXT NOT NULL,
    error_code TEXT,
    CONSTRAINT chk_delivery_attempts_status CHECK (status IN ('SENT', 'FAILED', 'SKIPPED'))
);

-- +goose Down
DROP TABLE IF EXISTS notification.delivery_attempts;
DROP TABLE IF EXISTS notification.notifications;
DROP SCHEMA IF EXISTS notification;
