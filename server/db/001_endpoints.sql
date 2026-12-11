CREATE TABLE IF NOT EXISTS endpoints (
    id              TEXT PRIMARY KEY,
    url             TEXT NOT NULL,
    signing_secret  TEXT NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
