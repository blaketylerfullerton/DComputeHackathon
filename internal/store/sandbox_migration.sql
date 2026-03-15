CREATE TABLE IF NOT EXISTS sandboxes (
    id         TEXT PRIMARY KEY,
    status     TEXT NOT NULL DEFAULT 'creating',
    image      TEXT NOT NULL DEFAULT '',
    source_url TEXT NOT NULL DEFAULT '',
    work_dir   TEXT NOT NULL DEFAULT '',
    timeout_ms BIGINT NOT NULL DEFAULT 300000,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT now() + INTERVAL '5 minutes',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sandboxes_status ON sandboxes(status);
CREATE INDEX IF NOT EXISTS idx_sandboxes_expires_at ON sandboxes(expires_at);
