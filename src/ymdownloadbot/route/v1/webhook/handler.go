package webhook

import (
	"context"
	"ymdownloadbot/agent"
	"ymdownloadbot/bot"
	"ymdownloadbot/contextaware"
	"ymdownloadbot/env"
	"ymdownloadbot/llm"
	"ymdownloadbot/repo"
)

type Handler struct {
	ctx        context.Context
	env        env.Config
	repository *repo.Repository
	bot        *bot.Bot
	llm        *llm.Client
	agent      *agent.Service
}

func NewHandler(
	ctx context.Context,
	envCfg env.Config,
	repository *repo.Repository,
	botClient *bot.Bot,
	llmClient *llm.Client,
	agentService *agent.Service,
) *Handler {
	return &Handler{
		ctx:        ctx,
		env:        envCfg,
		repository: repository,
		bot:        botClient,
		llm:        llmClient,
		agent:      agentService,
	}
}

func DIProvide(
	rootCtx *contextaware.RootCtx,
	envCfg env.Config,
	repo *repo.Repository,
	botClient *bot.Bot,
	llmClient *llm.Client,
	agentService *agent.Service,
) *Handler {
	return NewHandler(
		rootCtx,
		envCfg,
		repo,
		botClient,
		llmClient,
		agentService,
	)
}
