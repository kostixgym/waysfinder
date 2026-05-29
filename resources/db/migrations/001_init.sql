-- +goose Up
-- +goose StatementBegin
CREATE TABLE users (
    id           BIGSERIAL PRIMARY KEY,
    telegram_id  BIGINT NOT NULL UNIQUE,
    username     TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE dialog_state (
    user_id     BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    state       TEXT NOT NULL DEFAULT 'idle',
    data        JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE stations (
    code        TEXT PRIMARY KEY,
    title       TEXT NOT NULL,
    title_lower TEXT NOT NULL,
    country     TEXT,
    region      TEXT,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX stations_title_lower_idx ON stations (title_lower);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS stations_title_lower_idx;
DROP TABLE IF EXISTS stations;
DROP TABLE IF EXISTS dialog_state;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
