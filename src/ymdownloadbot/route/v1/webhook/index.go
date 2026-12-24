package webhook

import (
	"fmt"
	"net/http"
	"ymdownloadbot/env"
)

func Index(w http.ResponseWriter, r *http.Request) {
	//dop := middleware.GetReqID(r.Context())
	dop := fmt.Sprint(env.V.ENV)

	_, _ = w.Write([]byte("ACCESSED WEBHOOK INDEX " + dop))
}
