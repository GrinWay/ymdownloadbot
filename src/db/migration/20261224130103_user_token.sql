-- +goose Up

CREATE TABLE user_token
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES "user"(id) ON DELETE CASCADE,

    -- SHA-256: 32 байта
    token_hash BYTEA NOT NULL UNIQUE
        CHECK (OCTET_LENGTH(token_hash) = 32),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,

    -- NULL означает отсутствие срока действия
    expires_at TIMESTAMPTZ,

    -- NULL означает, что токен не отозван
    revoked_at TIMESTAMPTZ
);

CREATE INDEX user_token_user_id_idx
    ON user_token (user_id);

CREATE TRIGGER trigger_user_token_set_updated_at
    BEFORE UPDATE ON user_token
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();


-- +goose Down

DROP TABLE IF EXISTS user_token;