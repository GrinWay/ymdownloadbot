-- +goose Up

CREATE TABLE user_llm_token
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES "user"(id) ON DELETE CASCADE,

    token_encrypted BYTEA NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,

    -- NULL означает отсутствие срока действия
    expires_at TIMESTAMPTZ,

    -- NULL означает, что токен не отозван
    revoked_at TIMESTAMPTZ
);

CREATE INDEX user_llm_token_user_id_idx
    ON user_llm_token (user_id);

CREATE TRIGGER trigger_user_llm_token_set_updated_at
    BEFORE UPDATE ON user_llm_token
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();


-- +goose Down

DROP TABLE IF EXISTS user_llm_token;