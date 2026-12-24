package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"ymdownloadbot/auth"
	"ymdownloadbot/env"
	"ymdownloadbot/route/v1/webhook"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func runServer(ctx context.Context) {
	router := chi.NewRouter()
	registerMiddlewares(router)
	registerRoutes(ctx, router)

	// RUN http
	go func() {
		if err := http.ListenAndServe(":80", router); err != nil {
			log.Fatal(err)
		}
	}()

	// RUN https
	if err := http.ListenAndServeTLS(
		":443",
		"/certs/localhost.crt",
		"/certs/localhost.key",
		router,
	); err != nil {
		log.Fatal(err)
	}
}

func main() {
	rootCtx, cancel := signal.NotifyContext(
		context.Background(),
		os.Kill,
		os.Interrupt,
	)
	defer cancel()

	runServer(rootCtx)
}

func registerRoutes(ctx context.Context, router *chi.Mux) {
	// todo current for answers
	router.Group(func(router chi.Router) {
		router.Use(auth.Middleware(ctx))

		router.Route("/webhook", func(r chi.Router) {
			r.Get("/*", webhook.Index)
		})
	})

	// todo current for login
	//router.Group(func(router chi.Router) {
	//	router.Route("/webhook", func(r chi.Router) {
	//		r.Get("/*", webhook.Index)
	//	})
	//})
}

func registerMiddlewares(router *chi.Mux) {
	// Ограничивает время выполнения запроса
	router.Use(middleware.Timeout(env.V.HTTPRequestTimeout))

	// Перехватывает panic
	router.Use(middleware.Recoverer)

	// Запрет кеширования
	router.Use(middleware.NoCache)

	// Логирует в stdout HTTP-запросы
	router.Use(middleware.Logger)

	// Максимальное кол-во одновременно выполняемых запросов
	possibleParallelRequests := runtime.GOMAXPROCS(0)
	backlogLimit := possibleParallelRequests * env.V.BacklogLimitMultiplier
	router.Use(middleware.ThrottleBacklog(
		possibleParallelRequests,
		backlogLimit,
		env.V.ThrottleBacklogTimeout,
	))

	// Создаёт идентификатор запроса, хранит в контексте запроса
	router.Use(middleware.RequestID)

	// Очищает от лишних / в URL
	router.Use(middleware.CleanPath)
}
