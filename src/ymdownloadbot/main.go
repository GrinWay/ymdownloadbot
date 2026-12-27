package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"
	"ymdownloadbot/contextaware"
	"ymdownloadbot/logger"
	"ymdownloadbot/route"
	"ymdownloadbot/route/v1/asset"

	"ymdownloadbot/agent"
	"ymdownloadbot/bot"
	"ymdownloadbot/client"
	"ymdownloadbot/db"
	"ymdownloadbot/env"
	"ymdownloadbot/llm"
	"ymdownloadbot/llm/tool"
	"ymdownloadbot/repo"
	"ymdownloadbot/route/v1/webhook"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/dig"
)

func main() {
	di := dig.New()

	providers := []any{
		env.DIProvide,
		client.DIProvide,
		db.DIProvide,
		repo.DIProvide,
		bot.DIProvide,
		llm.DIProvide,
		tool.DIProvide,
		agent.DIProvide,
		contextaware.DIProvide,
		webhook.DIProvide,
		asset.DIProvide,
		route.DIProvide,
	}

	for _, p := range providers {
		if err := di.Provide(p); err != nil {
			log.Fatal(err)
		}
	}

	if err := di.Invoke(entrypoint); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func entrypoint(pool *pgxpool.Pool, rootCtx *contextaware.RootCtx, rootRouter *route.RootRouter) error {
	defer pool.Close()
	defer rootCtx.Cancel()

	httpSrv := &http.Server{
		Addr:              ":80",
		Handler:           rootRouter,
		ReadHeaderTimeout: 10 * time.Second,
	}
	httpsSrv := &http.Server{
		Addr:              ":443",
		Handler:           rootRouter,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErrors := make(chan error, 2)

	go func() {
		err := httpSrv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	go func() {
		err := httpsSrv.ListenAndServeTLS(
			"/certs/localhost.crt",
			"/certs/localhost.key",
		)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	var serveErr error

	select {
	case <-rootCtx.Done():
	case serveErr = <-serverErrors:
	}

	shutdownCtx, cancelShutdownCtx := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdownCtx()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.LogError(httpSrv.Close())
		if serveErr == nil {
			serveErr = err
		}
	}
	if err := httpsSrv.Shutdown(shutdownCtx); err != nil {
		logger.LogError(httpsSrv.Close())
		if serveErr == nil {
			serveErr = err
		}
	}

	return serveErr
}
