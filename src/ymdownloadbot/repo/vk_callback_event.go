package repo

import "context"

func (r *Repository) NewVKCallbackEvent(ctx context.Context, eventId string) (bool, error) {
	const sql = `
        INSERT INTO vk_callback_event (event_id)
        VALUES ($1)
        ON CONFLICT (event_id) DO NOTHING
    `

	tag, err := r.pool.Exec(ctx, sql, eventId)
	if err != nil {
		return false, err
	}

	return tag.RowsAffected() == 1, nil
}
