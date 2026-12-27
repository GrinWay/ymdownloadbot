package route

import (
	"runtime"
	"ymdownloadbot/env"
	"ymdownloadbot/route/v1/asset"
	"ymdownloadbot/route/v1/webhook"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type RootRouter struct {
	*chi.Mux
}

func NewRootRouter(
	envCfg env.Config,
	webhookHandler *webhook.Handler,
	assetHandler *asset.Handler,
) *RootRouter {
	router := chi.NewRouter()

	registerMiddlewares(
		router,
		envCfg,
	)

	router.Mount(
		"/webhook",
		webhook.Router(webhookHandler),
	)

	router.Mount(
		"/asset",
		asset.Router(assetHandler),
	)

	return new(RootRouter{router})
}

func DIProvide(
	envCfg env.Config,
	webhookHandler *webhook.Handler,
	assetHandler *asset.Handler,
) *RootRouter {
	return NewRootRouter(
		envCfg,
		webhookHandler,
		assetHandler,
	)
}

func registerMiddlewares(router *chi.Mux, cfg env.Config) {
	// Ограничивает время выполнения запроса.
	router.Use(middleware.Timeout(cfg.HTTPRequestTimeout))

	// Перехватывает panic.
	router.Use(middleware.Recoverer)

	// Запрет кеширования.
	router.Use(middleware.NoCache)

	// Логирует stdout HTTP-запросы.
	router.Use(middleware.Logger)

	// Максимальное количество одновременно выполняемых запросов.
	possibleParallelRequests := runtime.GOMAXPROCS(0)
	backlogLimit := possibleParallelRequests * cfg.BacklogLimitMultiplier
	router.Use(middleware.ThrottleBacklog(
		possibleParallelRequests,
		backlogLimit,
		cfg.ThrottleBacklogTimeout,
	))

	// Создаёт идентификатор запроса и хранит его в контексте.
	router.Use(middleware.RequestID)

	// Очищает от лишних / в URL.
	router.Use(middleware.CleanPath)
}
