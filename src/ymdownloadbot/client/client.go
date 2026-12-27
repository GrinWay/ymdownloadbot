package client

import (
	"net/http"

	"ymdownloadbot/env"
)

// Clients содержит HTTP-клиенты приложения.
// Разные клиенты нужны, чтобы в будущем их настройки можно было менять независимо.
type Clients struct {
	LLM   *http.Client
	VKBot *http.Client
}

func New(envCfg env.Config) *Clients {
	return &Clients{
		LLM: &http.Client{
			Timeout: envCfg.HTTPRequestTimeout,
		},
		VKBot: &http.Client{
			Timeout: envCfg.HTTPRequestTimeout,
		},
	}
}

func DIProvide(envCfg env.Config) *Clients {
	return New(envCfg)
}
