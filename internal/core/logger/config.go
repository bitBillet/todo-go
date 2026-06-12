package core_logger

import (
	"context"
	"fmt"
	"github.com/sethvargo/go-envconfig"
)

type LoggerConfig struct {
	Level  string `env:"LEVEL" required:"true"`
	Folder string `env:"FOLDER" required:"true"`
}

type Config struct {
	Logger LoggerConfig `env:",prefix=LOGGER_"`
}

func NewConfig() (LoggerConfig, error) {
	var conf Config
	loggerContext := context.Background()

	if err := envconfig.Process(loggerContext, &conf); err != nil {
		return LoggerConfig{}, fmt.Errorf("proccess envconfig: %w", err)
	}

	return conf.Logger, nil
}

func NewConfigMust() LoggerConfig {
	conf, err := NewConfig()

	if err != nil {
		err = fmt.Errorf("get LoggerConfig: %w", err)
		panic(err)
	}

	return conf
}
