-- +goose Up

CREATE TABLE vk_callback_event (
  event_id TEXT PRIMARY KEY,
  received_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down

DROP TABLE vk_callback_event;