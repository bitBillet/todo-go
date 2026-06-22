package core_postgres_pool

import (
	"context"
	"fmt"
	"github.com/sethvargo/go-envconfig"
	"time"
)

type Config struct {
	Host     string        `env:"HOST" required:"true"`
	Port     string        `env:"PORT" default:"5432"`
	User     string        `env:"USER" required:"true"`
	Password string        `env:"PASSWORD" required:"true"`
	Database string        `env:"DB" required:"true"`
	Timeout  time.Duration `env:"TIMEOUT" required:"true"`
}

type PostgresConfig struct {
	Config Config `env:",prefix=POSTGRES_"`
}

func NewConfig() (Config, error) {
	var conf PostgresConfig

	ctx := context.Background()

	if err := envconfig.Process(ctx, &conf); err != nil {
		return Config{}, fmt.Errorf("proccess envconfig: %w", err)
	}

	return conf.Config, nil
}

func NewConfigMust() Config {
	conf, err := NewConfig()

	if err != nil {
		err = fmt.Errorf("get postgres connection pool config: %w", err)
		panic(err)
	}
	
	return conf
}
