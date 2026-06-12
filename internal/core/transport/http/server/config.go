package core_http_server

import (
	"context"
	"fmt"
	"github.com/sethvargo/go-envconfig"
	"time"
)

type Config struct {
	Addr            string        `env:"ADDR" required:"true"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" required:"true"`
}

type ServerConfig struct {
	Config Config `env:",prefix=HTTP_"`
}

func NewConfig() (Config, error) {
	var cfg ServerConfig

	if err := envconfig.Process(context.Background(), &cfg); err != nil {
		return Config{}, fmt.Errorf("process envconfig %w", err)
	}

	return cfg.Config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()

	if err != nil {
		err = fmt.Errorf("get HTTP server config: %w", err)
		panic(err)
	}

	return config
}
