-- +goose Up

CREATE TABLE "user"
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    vk_user_id BIGINT NOT NULL UNIQUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ,

    disabled_at TIMESTAMPTZ
);

CREATE TRIGGER user_set_updated_at
    BEFORE UPDATE ON "user"
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();


-- +goose Down

DROP TABLE IF EXISTS "user";