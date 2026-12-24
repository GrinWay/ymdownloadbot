package asset

import (
	"context"
	"net/http"
)

func downloadAsset(ctx context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		// todo current
	}
}
