package webhook

import (
	"net/http"
)

func Index(w http.ResponseWriter, r *http.Request) {
	param := r.URL.Query().Get("page")

	_, _ = w.Write([]byte("ACCESSED WEBHOOK INDEX " + param))
}
