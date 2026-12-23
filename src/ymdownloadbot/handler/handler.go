package handler

import "net/http"

func Root(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("grinway is working!"))
}
