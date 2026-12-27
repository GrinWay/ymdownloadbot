package fixture

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (f *Fixture) Asset(count int) ([]string, error) {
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
		userID := userIDs[i%len(userIDs)]
		torrentID := f.fake.UUID()
		absPath := fmt.Sprintf("/var/lib/ymdownloadbot/assets/%s", f.fake.UUID())

		var assetID string
		err := tx.QueryRow(ctx, `
			INSERT INTO asset (
				user_id,
				torrent_id,
				abs_path
			)
			VALUES ($1, $2, $3)
			RETURNING id
		`, userID, torrentID, absPath).Scan(&assetID)
		if err != nil {
			return nil, fmt.Errorf("insert asset #%d: %w", i+1, err)
		}

		ids = append(ids, assetID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return ids, nil
}
