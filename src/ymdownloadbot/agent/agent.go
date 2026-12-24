package agent

import (
	"context"
	"ymdownloadbot/client"
	"ymdownloadbot/env"

	"github.com/grinway/aicommon"
)

func Run(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	return a.Run(ctx, systemPrompt, userPrompt)
}

var a = new(aicommon.Agent{
	URL:         env.V.LLMApiURI.JoinPath("/chat/completions").String(),
	Model:       env.V.LLMModel,
	Client:      client.LLM.Client,
	Iterations:  env.V.LLMIterations,
	Temperature: env.V.LLMTemperature,
})

func init() {
	// todo current register tools
	//Agent.RegisterTools(...)
}
