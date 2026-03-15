CREATE TABLE IF NOT EXISTS jobs (
    id         TEXT PRIMARY KEY,
    status     TEXT NOT NULL DEFAULT 'pending',
    image      TEXT NOT NULL,
    command    TEXT NOT NULL,
    code       TEXT NOT NULL DEFAULT '',
    result     TEXT NOT NULL DEFAULT '',
    logs       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);

ALTER TABLE jobs ADD COLUMN IF NOT EXISTS hostname TEXT NOT NULL DEFAULT '';
