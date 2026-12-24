package env

import (
	"fmt"
	"log"
	"net/url"
	"time"

	e "github.com/caarlos0/env/v11"
)

var V envs

type envs struct {
	ENV string `env:"ENV"`

	HTTPRequestTimeout     time.Duration `env:"HTTP_REQUEST_TIMEOUT"`
	ThrottleBacklogTimeout time.Duration `env:"THROTTLE_BACKLOG_TIMEOUT"`
	BacklogLimitMultiplier int           `env:"BACKLOG_LIMIT_MULTIPLIER"`

	YmBotToken string `env:"YM_BOT_TOKEN"`
	YmApiURI   string `env:"YM_API_URI"`

	PostgresDB       string `env:"POSTGRES_DB"`
	PostgresUser     string `env:"POSTGRES_USER"`
	PostgresPassword string `env:"POSTGRES_PASSWORD"`
	PostgresPort     int    `env:"POSTGRES_PORT"`

	LLMApiURI url.URL `env:"LLM_API_URI"`
}

func init() {
	if err := loadEnv(); err != nil {
		log.Fatal(err)
	}
}

func loadEnv() error {
	var err error

	V, err = e.ParseAs[envs]()
	if err != nil {
		return fmt.Errorf("%w: %w", LoadEnvErr, err)
	}

	return nil
}
