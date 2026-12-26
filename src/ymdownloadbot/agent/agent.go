package agent

import (
	"context"
	"ymdownloadbot/client"
	"ymdownloadbot/env"
	"ymdownloadbot/llm/tool"

	"github.com/grinway/aicommon"
)

func Run(
	ctx context.Context,
	systemPrompt,
	userPrompt string,
	rawLLMToken string,
) (string, error) {
	agent := new(aicommon.Agent{
		URL:         env.V.LLMApiURI.JoinPath("/chat/completions").String(),
		Model:       env.V.LLMModel,
		Client:      client.LLM,
		Iterations:  env.V.LLMIterations,
		Temperature: env.V.LLMTemperature,
	})

	agent.RegisterRequestProcessors(
		llmTokenReqProcessor(rawLLMToken),
	)

	agent.RegisterTools(
		tool.DeleteCurrentUser{},
	)

	return agent.Run(ctx, systemPrompt, userPrompt)
}
