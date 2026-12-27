package db

import (
	"context"
	"fmt"
	"net/url"
	"time"
	"ymdownloadbot/contextaware"
	"ymdownloadbot/env"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool создаёт и проверяет PostgreSQL connection pool.
// Экземпляр пула создаётся DI-контейнером один раз и передаётся репозиториям.
func NewPool(ctx context.Context, dbURL url.URL) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dbURL.String())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", PoolCreationErr, err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("%w: %w", PoolPingErr, err)
	}

	return pool, nil
}

func DIProvide(rootCtx *contextaware.RootCtx, envCfg env.Config) (*pgxpool.Pool, error) {
	return NewPool(rootCtx, envCfg.PostgresURL)
}
