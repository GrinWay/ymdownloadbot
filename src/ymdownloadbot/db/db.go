package db

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool уже безопасен с точки зрения конкурентности, оставляем глобальной переменной
var Pool *pgxpool.Pool

func NewPool(ctx context.Context, dbURL url.URL) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(
		ctx,
		dbURL.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", PoolCreationErr, err)
	}

	// Проверяем подключение к БД.
	ctx, cancel := context.WithTimeout(
		ctx,
		3*time.Second,
	)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("%w: %w", PoolPingErr, err)
	}

	return pool, nil
}
