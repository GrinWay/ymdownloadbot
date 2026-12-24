package webhook

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Router(ctx context.Context) http.Handler {
	router := chi.NewRouter()

	router.Get("/", Index(ctx))

	return router
}
