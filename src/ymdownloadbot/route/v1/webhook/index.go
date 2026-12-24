package webhook

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"ymdownloadbot/agent"
	"ymdownloadbot/env"
)

func Index(ctx context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		messageBytes, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusExpectationFailed)
			return
		}

		resp, err := agent.Run(
			ctx,
			env.V.LLMSysPrompt,
			string(messageBytes),
		)

		if err != nil {
			fmt.Println(err)
			return
		}

		_, err = w.Write([]byte(resp))
		if err != nil {
			w.WriteHeader(http.StatusExpectationFailed)
			return
		}
	}
}
