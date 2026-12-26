package repo

import (
	"context"
	"ymdownloadbot/db"
)

func DeleteUserByVkUserId(ctx context.Context, vkUserId int64) (bool, error) {
	const sql = `
DELETE FROM "user"
WHERE vk_user_id = $1
`

	tag, err := db.Pool.Exec(ctx, sql, vkUserId)
	if err != nil {
		return false, err
	}

	return 0 < tag.RowsAffected(), nil
}

func NewUser(ctx context.Context, vkUserId int64) error {
	const sql = `
INSERT INTO "user" (vk_user_id) VALUES ($1)
`
	_, err := db.Pool.Exec(ctx, sql, vkUserId)
	return err
}

func GetUserIdByVkUserId(ctx context.Context, vkUserId int64) (string, error) {
	const sql = `
SELECT id
FROM "user"
WHERE vk_user_id = $1
`
	var userId string

	err := db.Pool.QueryRow(
		ctx,
		sql,
		vkUserId,
	).Scan(&userId)

	return userId, err
}
