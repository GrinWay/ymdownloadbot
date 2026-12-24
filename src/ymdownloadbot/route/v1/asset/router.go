package asset

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Router(ctx context.Context) http.Handler {
	router := chi.NewRouter()

	router.Get("/download/{id}", downloadAsset(ctx))

	return router
}
