package client

import (
	"net/http"
	"ymdownloadbot/env"
)

var LLM = &http.Client{
	Timeout: env.V.HTTPRequestTimeout,
}

var VkBot = http.Client{
	Timeout: env.V.HTTPRequestTimeout,
}
