package webhook

import (
	"context"
	"net/http"
	"ymdownloadbot/auth"

	"github.com/go-chi/chi/v5"
)

func Router(ctx context.Context) http.Handler {
	router := chi.NewRouter()

	router.Use(auth.Middleware(ctx))

	router.Get("/", Index(ctx))

	return router
}
