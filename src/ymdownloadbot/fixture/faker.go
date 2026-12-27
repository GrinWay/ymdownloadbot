package fixture

import (
	"context"
	"fmt"
	"math/rand"

	"ymdownloadbot/env"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Fixture struct {
	fake            *gofakeit.Faker
	db              *pgxpool.Pool
	llmSecureSecret []byte
}

func New(pool *pgxpool.Pool, envCfg env.Config) *Fixture {
	return &Fixture{
		fake:            gofakeit.New(rand.Uint64()),
		db:              pool,
		llmSecureSecret: []byte(envCfg.LLMSecureSecret),
	}
}

func DIProvide(pool *pgxpool.Pool, envCfg env.Config) *Fixture {
	return New(pool, envCfg)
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
