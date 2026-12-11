CREATE TABLE IF NOT EXISTS delivery_attempts (
    id              BIGSERIAL PRIMARY KEY,
    event_id        TEXT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    attempt_number  INT NOT NULL,
    status_code     INT,
    succeeded       BOOLEAN NOT NULL,
    duration_ms     INT NOT NULL,
    error           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (event_id, attempt_number)
);

CREATE INDEX IF NOT EXISTS idx_attempts_event ON delivery_attempts (event_id);
