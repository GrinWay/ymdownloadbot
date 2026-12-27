package asset

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Router(handler *Handler) http.Handler {
	router := chi.NewRouter()
	router.Get("/download/{id}", handler.downloadAsset)
	return router
}
