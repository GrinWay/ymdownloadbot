package repo

import "context"

func (r *Repository) DeleteUserByVkUserId(ctx context.Context, vkUserId int64) (bool, error) {
	const sql = `
DELETE FROM "user"
WHERE vk_user_id = $1
`

	tag, err := r.pool.Exec(ctx, sql, vkUserId)
	if err != nil {
		return false, err
	}

	return tag.RowsAffected() > 0, nil
}

func (r *Repository) NewUser(ctx context.Context, vkUserId int64) error {
	const sql = `
INSERT INTO "user" (vk_user_id) VALUES ($1)
`
	_, err := r.pool.Exec(ctx, sql, vkUserId)
	return err
}

func (r *Repository) GetUserIdByVkUserId(ctx context.Context, vkUserId int64) (string, error) {
	const sql = `
SELECT id
FROM "user"
WHERE vk_user_id = $1
`
	var userId string

	err := r.pool.QueryRow(ctx, sql, vkUserId).Scan(&userId)
	return userId, err
}
