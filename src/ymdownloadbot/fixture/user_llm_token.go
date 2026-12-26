package fixture

import (
	"context"
	"crypto/rand"
	"fmt"
	"ymdownloadbot/env"
	"ymdownloadbot/secure"

	"github.com/jackc/pgx/v5"
)

func UserLLMToken(count int) ([]string, error) {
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

	var userIDs []string

	if count > 0 {
		userIDs, err = getUserIDs(ctx, tx)
		if err != nil {
			return nil, fmt.Errorf("get user ids: %w", err)
		}
	}

	for i := 0; i < count; i++ {
		userId := userIDs[i%len(userIDs)]

		rawToken := make([]byte, 32)

		if _, err := rand.Read(rawToken); err != nil {
			return nil, fmt.Errorf("generate token #%d: %w", i+1, err)
		}

		tokenEncrypted, err := secure.Encrypt(
			string(rawToken),
			[]byte(env.V.LLMSecureSecret),
		)
		if err != nil {
			return nil, fmt.Errorf("encrypt token: %w", err)
		}

		var tokenID string

		err = tx.QueryRow(ctx, `
			INSERT INTO user_token (
				user_id,
				token_encrypted
			)
			VALUES ($1, $2)
			RETURNING id
		`,
			userId,
			tokenEncrypted[:],
		).Scan(&tokenID)

		if err != nil {
			return nil, fmt.Errorf("insert user token #%d: %w", i+1, err)
		}

		ids = append(ids, tokenID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return ids, nil
}
