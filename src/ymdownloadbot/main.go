package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"ymdownloadbot/route/v1/webhook"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func runServer(ctx context.Context) {
	router := chi.NewRouter()
	registerMiddlewares(router)
	registerRoutes(router)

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

func registerMiddlewares(router *chi.Mux) {
	// Создаёт идентификатор запроса
	router.Use(middleware.RequestID)

	// Логирует в stdout HTTP-запросы
	router.Use(middleware.Logger)

	// Перехватывает panic
	router.Use(middleware.Recoverer)
}

func registerRoutes(router *chi.Mux) {
	router.Route("/webhook", func(r chi.Router) {
		r.Get("/*", webhook.Index)
	})
}
