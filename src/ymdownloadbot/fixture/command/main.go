package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"ymdownloadbot/db"
	"ymdownloadbot/env"
	"ymdownloadbot/fixture"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/dig"
)

func main() {
	userCount := flag.Int("user-count", 3, "Number of users")
	userTokenCount := flag.Int("user-token-count", 3, "Number of user tokens")
	assetCount := flag.Int("asset-count", 3, "Number of assets")
	flag.Parse()

	cfg, err := env.Load()
	if err != nil {
		log.Fatal(err)
	}

	di := dig.New()

	providers := []interface{}{
		func() env.Config {
			return cfg
		},
		func(cfg env.Config) (*pgxpool.Pool, error) {
			return db.NewPool(context.Background(), cfg.PostgresURL)
		},
		fixture.DIProvide,
	}

	for _, provider := range providers {
		if err := di.Provide(provider); err != nil {
			log.Fatal(err)
		}
	}

	err = di.Invoke(func(f *fixture.Fixture, pool *pgxpool.Pool) error {
		defer pool.Close()

		userIDs, err := f.User(*userCount)
		if err != nil {
			return err
		}
		fmt.Println("Generated user ids:", userIDs)

		tokenIDs, err := f.UserLLMToken(*userTokenCount)
		if err != nil {
			return err
		}
		fmt.Println("Generated user token ids:", tokenIDs)

		assetIDs, err := f.Asset(*assetCount)
		if err != nil {
			return err
		}
		fmt.Println("Generated asset ids:", assetIDs)

		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}
