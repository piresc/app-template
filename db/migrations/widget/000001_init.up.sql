CREATE TABLE IF NOT EXISTS widgets (
    id              VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    owner_id        VARCHAR(36) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    quantity        INTEGER NOT NULL DEFAULT 0,
    idempotency_key VARCHAR(255) UNIQUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_widgets_owner ON widgets(owner_id);
