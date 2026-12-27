package agent

import (
	"context"
	"net/http"

	"ymdownloadbot/client"
	"ymdownloadbot/env"
	"ymdownloadbot/llm/tool"

	"github.com/grinway/aicommon"
)

type Service struct {
	env               env.Config
	httpClient        *http.Client
	deleteCurrentUser *tool.DeleteCurrentUser
}

func New(envCfg env.Config, clients *client.Clients, deleteCurrentUser *tool.DeleteCurrentUser) *Service {
	return &Service{
		env:               envCfg,
		httpClient:        clients.LLM,
		deleteCurrentUser: deleteCurrentUser,
	}
}

func DIProvide(envCfg env.Config, clients *client.Clients, deleteCurrentUser *tool.DeleteCurrentUser) *Service {
	return New(envCfg, clients, deleteCurrentUser)
}

func (s *Service) Run(
	ctx context.Context,
	systemPrompt string,
	userPrompt string,
	rawLLMToken string,
) (string, error) {
	llmAgent := &aicommon.Agent{
		URL:         s.env.LLMApiURI.JoinPath("/chat/completions").String(),
		Model:       s.env.LLMModel,
		Client:      s.httpClient,
		Iterations:  s.env.LLMIterations,
		Temperature: s.env.LLMTemperature,
	}

	llmAgent.RegisterRequestProcessors(
		llmTokenReqProcessor(rawLLMToken),
	)

	llmAgent.RegisterTools(
		s.deleteCurrentUser,
	)

	return llmAgent.Run(ctx, systemPrompt, userPrompt)
}
