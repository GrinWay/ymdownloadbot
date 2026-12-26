package repo

import (
	"context"
	"ymdownloadbot/db"
	"ymdownloadbot/entity"
	"ymdownloadbot/env"
	"ymdownloadbot/secure"

	"github.com/jackc/pgx/v5"
)

func GetUserLLMToken(ctx context.Context, userId string) (entity.UserLLMToken, error) {
	const sql = `
SELECT *
FROM user_llm_token
WHERE user_id = $1
`

	rows, err := db.Pool.Query(ctx, sql, userId)
	if err != nil {
		return entity.UserLLMToken{}, err
	}

	userLLMToken, err := pgx.CollectExactlyOneRow(
		rows,
		pgx.RowToStructByName[entity.UserLLMToken],
	)
	if err != nil {
		return entity.UserLLMToken{}, err
	}

	return userLLMToken, nil
}

func NewUserLLMToken(ctx context.Context, vkUserId int64, rawLLMToken string) error {
	tokenEncrypted, err := secure.Encrypt(
		rawLLMToken,
		[]byte(env.V.LLMSecureSecret),
	)
	if err != nil {
		return err
	}

	const sql = `
INSERT INTO user_llm_token (user_id, token_encrypted)
SELECT id, $2
FROM "user"
WHERE "vk_user_id" = $1
`

	_, err = db.Pool.Exec(ctx, sql, vkUserId, tokenEncrypted)
	if err != nil {
		return err
	}

	return nil
}
