package fixture

import (
	"context"
	"fmt"
	"math/rand"
	"ymdownloadbot/db"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fakerType struct {
	fake *gofakeit.Faker
	db   *pgxpool.Pool
}

var f = fakerType{
	fake: gofakeit.New(rand.Uint64()),
	db:   db.Pool,
}

func getUserIDs(ctx context.Context, tx pgx.Tx) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT id FROM "user"`)
	if err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)

	for rows.Next() {
		var id string

		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan user id: %w", err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	if len(ids) == 0 {
		return nil, fmt.Errorf("no users found")
	}

	return ids, nil
}
