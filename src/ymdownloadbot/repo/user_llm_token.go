package repo

import (
	"context"

	"ymdownloadbot/entity"
	"ymdownloadbot/secure"

	"github.com/jackc/pgx/v5"
)

// GetUserLLMToken возвращает последний действующий токен пользователя.
// Схема допускает хранение нескольких токенов на одного пользователя,
// поэтому нельзя использовать SELECT * WHERE user_id = $1 без ограничения.
func (r *Repository) GetUserLLMToken(ctx context.Context, userId string) (entity.UserLLMToken, error) {
	const sql = `
SELECT
    id,
    user_id,
    token_encrypted,
    created_at,
    updated_at,
    last_used_at,
    expires_at,
    revoked_at
FROM user_llm_token
WHERE user_id = $1
  AND revoked_at IS NULL
  AND (expires_at IS NULL OR expires_at > NOW())
ORDER BY created_at DESC
LIMIT 1
`

	rows, err := r.pool.Query(ctx, sql, userId)
	if err != nil {
		return entity.UserLLMToken{}, err
	}
	defer rows.Close()

	userLLMToken, err := pgx.CollectExactlyOneRow(
		rows,
		pgx.RowToStructByName[entity.UserLLMToken],
	)
	if err != nil {
		return entity.UserLLMToken{}, err
	}

	return userLLMToken, nil
}

func (r *Repository) NewUserLLMToken(ctx context.Context, vkUserId int64, rawLLMToken string) error {
	tokenEncrypted, err := secure.Encrypt(rawLLMToken, r.llmSecret)
	if err != nil {
		return err
	}

	const sql = `
INSERT INTO user_llm_token (user_id, token_encrypted)
SELECT id, $2
FROM "user"
WHERE vk_user_id = $1
`

	_, err = r.pool.Exec(ctx, sql, vkUserId, tokenEncrypted)
	return err
}
