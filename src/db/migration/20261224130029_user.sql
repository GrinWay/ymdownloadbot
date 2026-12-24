-- +goose Up

CREATE TABLE users
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    vk_user_id BIGINT UNIQUE,
    vk_screen_name TEXT,
    vk_first_name TEXT,
    vk_last_name TEXT,
    vk_photo_url TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ,

    disabled_at TIMESTAMPTZ
);

CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();


-- +goose Down

DROP TABLE IF EXISTS users;