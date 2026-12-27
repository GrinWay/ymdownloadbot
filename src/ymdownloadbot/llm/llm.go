package llm

import (
	"context"
	"net/http"

	"ymdownloadbot/client"
	"ymdownloadbot/env"
)

type Client struct {
	env        env.Config
	httpClient *http.Client
}

func New(envCfg env.Config, clients *client.Clients) *Client {
	return &Client{
		env:        envCfg,
		httpClient: clients.LLM,
	}
}

func DIProvide(envCfg env.Config, clients *client.Clients) *Client {
	return New(envCfg, clients)
}

func (c *Client) IsValidToken(ctx context.Context, rawToken string) error {
	authReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.env.LLMApiURI.JoinPath("/models").String(),
		http.NoBody,
	)
	if err != nil {
		return err
	}

	authReq.Header.Set("Authorization", "Bearer "+rawToken)

	resp, err := c.httpClient.Do(authReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return InvalidLLMTokenErr
	}

	return nil
}
