CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    username   TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS urls (
    id             SERIAL PRIMARY KEY,
    url            TEXT NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    expired_at     TIMESTAMPTZ,
    author_user_id INTEGER REFERENCES users(id) ON DELETE CASCADE
);

ALTER TABLE urls ADD COLUMN IF NOT EXISTS author_user_id INTEGER REFERENCES users(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_urls_author_user_id ON urls(author_user_id);
