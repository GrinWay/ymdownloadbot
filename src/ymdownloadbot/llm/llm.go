package llm

import (
	"context"
	"net/http"
	"ymdownloadbot/client"
	"ymdownloadbot/env"
)

func IsValidToken(rawToken string) error {
	ctx := context.Background()

	authReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		env.V.LLMApiURI.JoinPath("/models").String(),
		http.NoBody,
	)
	if err != nil {
		return err
	}

	authReq.Header.Set("Authorization", "Bearer "+rawToken)
	resp, err := client.LLM.Do(authReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if http.StatusOK != resp.StatusCode {
		return InvalidLLMTokenErr
	}

	return nil
}
