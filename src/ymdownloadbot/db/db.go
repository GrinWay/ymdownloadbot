package db

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"
	"ymdownloadbot/env"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func init() {
	if err := initPool(env.V.PostgresURL); err != nil {
		log.Fatal(err)
	}
}

func initPool(databaseURL url.URL) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	if nil != Pool {
		return nil
	}

	pool, err := pgxpool.New(ctx, databaseURL.String())
	if err != nil {
		return fmt.Errorf("%w: %w", PoolCreationErr, err)
	}

	pingCtx, pingCancel := context.WithTimeout(
		ctx,
		time.Second,
	)
	defer pingCancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return fmt.Errorf("%w: %w", PoolPingErr, err)
	}

	Pool = pool
	return nil
}
