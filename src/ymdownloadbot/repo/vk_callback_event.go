package repo

import (
	"context"

	"ymdownloadbot/db"
)

func NewVKCallbackEvent(ctx context.Context, eventId string) (bool, error) {
	const sql = `
        INSERT INTO vk_callback_event (event_id)
        VALUES ($1)
        ON CONFLICT (event_id) DO NOTHING
    `

	tag, err := db.Pool.Exec(ctx, sql, eventId)
	if err != nil {
		return false, err
	}

	return 1 == tag.RowsAffected(), nil
}
