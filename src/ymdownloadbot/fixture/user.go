package fixture

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (f *Fixture) User(count int) ([]string, error) {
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
		vkUserId := int64(i + 1)

		var userId string
		err := tx.QueryRow(ctx, `
			INSERT INTO "user" (vk_user_id)
			VALUES ($1)
			RETURNING id
		`, vkUserId).Scan(&userId)
		if err != nil {
			return nil, fmt.Errorf("insert user #%d: %w", i+1, err)
		}

		ids = append(ids, userId)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return ids, nil
}
