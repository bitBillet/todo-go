package core_http_server

import (
	"context"
	"fmt"
	"github.com/sethvargo/go-envconfig"
	"time"
)

type Config struct {
	Addr            string        `envconfig:"ADDR" required:"true"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" required:"true"`
}

func NewConfig() (Config, error) {
	var cfg Config
	ctx := context.Context(context.Background())
	ctx.Value("HTTP")
	if err := envconfig.Process(ctx, &cfg); err != nil {
		return Config{}, fmt.Errorf("process envconfig %w", err)
	}

	return cfg, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()

	if err != nil {
		err = fmt.Errorf("get HTTP server config: %w", err)
		panic(err)
	}

	return config
}
