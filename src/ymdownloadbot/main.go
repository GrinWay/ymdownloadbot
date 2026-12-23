package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"ymdownloadbot/handler"
)

func runServer(ctx context.Context) {
	http.HandleFunc("/", handler.Root)

	// http
	go func() {
		if err := http.ListenAndServe(":80", nil); err != nil {
			log.Fatal(err)
		}
	}()

	// https
	if err := http.ListenAndServeTLS(
		":443",
		"/certs/localhost.crt",
		"/certs/localhost.key",
		nil,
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
