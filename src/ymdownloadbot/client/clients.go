package client

import (
	"net/http"
	"ymdownloadbot/env"
)

var LLM, _ = NewClient(
	env.V.LLMApiURI.String(),
	new(http.Client{
		Timeout: env.V.HTTPRequestTimeout,
	}),
)
