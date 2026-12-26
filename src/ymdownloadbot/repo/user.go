package repo

import (
	"context"
	"time"
	"ymdownloadbot/db"
	"ymdownloadbot/entity"

	"github.com/jackc/pgx/v5"
)

func GetUser(id string) (entity.User, error) {
	// todo current
	return entity.User{}, nil
}

func GetUserIdByVkUserId(vkUserId string) (string, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	sql := `
SELECT id
FROM "user"
WHERE vk_user_id = $1
`
	rows, err := db.Pool.Query(
		ctx,
		sql,
		vkUserId,
	)
	if err != nil {
		return "", err
	}

	userId, err := pgx.CollectOneRow(
		rows,
		pgx.RowToStructByNameLax[string],
	)
	if err != nil {
		return "", err
	}

	return userId, nil
}
