-- +goose Up

CREATE TABLE "user"
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    vk_user_id BIGINT NOT NULL UNIQUE,
    vk_screen_name TEXT,
    vk_first_name TEXT,
    vk_last_name TEXT,
    vk_photo_url TEXT,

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