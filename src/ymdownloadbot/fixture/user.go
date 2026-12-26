package fixture

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func User(count int) ([]string, error) {
	if count < 0 {
		return nil, fmt.Errorf("count cannot be negative")
	}

	ctx := context.Background()
	ids := make([]string, 0, count)

	tx, err := f.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for i := 0; i < count; i++ {
		vkUserID := int64(i + 1)

		var userID string

		err := tx.QueryRow(ctx, `
			INSERT INTO "user" (
				vk_user_id,
			)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`,
			vkUserID,
		).Scan(&userID)

		if err != nil {
			return nil, fmt.Errorf("insert user #%d: %w", i+1, err)
		}

		ids = append(ids, userID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return ids, nil
}
