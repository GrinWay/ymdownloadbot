-- +goose Up

CREATE TYPE asset_status AS ENUM (
    'bot-queued',
    'bot-downloading',
    'bot-download-error',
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

    torrent_id VARCHAR(255) NOT NULL,

    info_hash VARCHAR(64),

    status asset_status NOT NULL DEFAULT 'bot-queued',

    -- Состояние qBittorrent: downloading, stalledDL, queuedDL и т.д.
    qbittorrent_state VARCHAR(64),

    -- Информация о загрузке.
    progress NUMERIC(5, 2) NOT NULL DEFAULT 0,
    downloaded_bytes BIGINT NOT NULL DEFAULT 0,
    total_bytes BIGINT,
    download_speed BIGINT NOT NULL DEFAULT 0,
    eta_seconds BIGINT,

    -- Ошибка загрузки.
    error_message TEXT,

    -- Путь к скачанному ресурсу.
    abs_path TEXT,

    -- Временные отметки.
    download_started_at TIMESTAMPTZ,
    downloaded_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_asset_user_torrent
        UNIQUE (user_id, torrent_id),

    CONSTRAINT chk_asset_progress
        CHECK (progress BETWEEN 0 AND 100),

    CONSTRAINT chk_asset_downloaded_bytes
        CHECK (downloaded_bytes >= 0),

    CONSTRAINT chk_asset_total_bytes
        CHECK (total_bytes IS NULL OR total_bytes >= 0),

    CONSTRAINT chk_asset_download_speed
        CHECK (download_speed >= 0),

    CONSTRAINT chk_asset_eta
        CHECK (eta_seconds IS NULL OR eta_seconds >= 0),

    CONSTRAINT chk_asset_info_hash
        CHECK (
            info_hash IS NULL
                OR lower(info_hash) ~ '^([0-9a-f]{40}|[0-9a-f]{64})$'
)
    );

CREATE INDEX idx_asset_user_id
    ON asset (user_id);

CREATE INDEX idx_asset_user_status
    ON asset (user_id, status);

CREATE INDEX idx_asset_info_hash
    ON asset (info_hash);

CREATE TRIGGER asset_set_updated_at
    BEFORE UPDATE ON asset
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();


-- +goose Down

DROP TABLE IF EXISTS asset;
DROP TYPE IF EXISTS asset_status;