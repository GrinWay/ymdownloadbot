-- +goose Up

CREATE TYPE asset_status AS ENUM (
    'bot-downloading',
    'bot-downloaded',
    'internal-processing',
    'ready-for-client-downloading',
    'client-downloading',
    'client-download-error',
    'client-downloaded',
    'user-deleted'
);

CREATE TABLE asset
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES "user"(id),

    torrent_id VARCHAR(255) NOT NULL UNIQUE

    status asset_status NOT NULL DEFAULT 'bot-downloading',

    abs_path TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_asset_user_id ON asset (user_id);

CREATE TRIGGER asset_set_updated_at
    BEFORE UPDATE ON asset
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();


-- +goose Down

DROP TABLE IF EXISTS asset;
DROP TYPE IF EXISTS asset_status;