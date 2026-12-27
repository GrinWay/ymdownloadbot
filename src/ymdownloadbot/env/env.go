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
	ENV string `env:"ENV,required"`

	HTTPRequestTimeout     time.Duration `env:"HTTP_REQUEST_TIMEOUT,required"`
	ThrottleBacklogTimeout time.Duration `env:"THROTTLE_BACKLOG_TIMEOUT,required"`
	BacklogLimitMultiplier int           `env:"BACKLOG_LIMIT_MULTIPLIER,required"`

	VkSecret           string  `env:"VK_SECRET,required"`
	VkGroupId          int64   `env:"VK_GROUP_ID,required"`
	VkConfirmationCode string  `env:"VK_CONFIRMATION_CODE,required"`
	VkBotApiURL        url.URL `env:"VK_BOT_API_URL,required"`
	VkApiVersion       string  `env:"VK_API_VERSION,required"`
	VkAccessToken      string  `env:"VK_ACCESS_TOKEN,required"`

	RutrackerLogin    string `env:"RUTRACKER_LOGIN,required"`
	RutrackerPassword string `env:"RUTRACKER_PASSWORD,required"`

	QbittorrentUrl      string `env:"QBITTORRENT_URL,required"`
	QbittorrentUsername string `env:"QBITTORRENT_USERNAME,required"`
	QbittorrentPassword string `env:"QBITTORRENT_PASSWORD,required"`

	PostgresURL url.URL `env:"POSTGRES_URL,required"`

	LLMSecureSecret string  `env:"LLM_SECURE_SECRET,required"`
	LLMApiURI       url.URL `env:"LLM_API_URI,required"`
	LLMModel        string  `env:"LLM_MODEL,required"`
	LLMIterations   int     `env:"LLM_ITERATIONS,required"`
	LLMTemperature  float32 `env:"LLM_TEMPERATURE,required"`
	LLMSysPrompt    string  `env:"LLM_SYS_PROMPT,required"`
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
