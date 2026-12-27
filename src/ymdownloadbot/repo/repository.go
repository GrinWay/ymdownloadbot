package repo

import (
	"ymdownloadbot/env"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository содержит зависимости доступа к данным.
// Репозитории больше не обращаются к глобальному db.Pool.
type Repository struct {
	pool      *pgxpool.Pool
	llmSecret []byte
}

func New(pool *pgxpool.Pool, envCfg env.Config) *Repository {
	return &Repository{
		pool:      pool,
		llmSecret: []byte(envCfg.LLMSecureSecret),
	}
}

func DIProvide(pool *pgxpool.Pool, envCfg env.Config) *Repository {
	return New(pool, envCfg)
}
