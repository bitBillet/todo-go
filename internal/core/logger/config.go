package core_logger

import (
	"context"
	"fmt"
	"github.com/sethvargo/go-envconfig"
)

type LoggerConfig struct {
	Level  string `envconfig:"LEVEL" required:"true"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

func NewConfig() (LoggerConfig, error) {
	var conf LoggerConfig
	loggerContext := context.Context(context.Background())
	loggerContext.Value("LOGGER")

	if err := envconfig.Process(loggerContext, &conf); err != nil {
		return LoggerConfig{}, fmt.Errorf("proccess envconfig: %w", err)
	}

	return conf, nil
}

func NewConfigMust() LoggerConfig {
	conf, err := NewConfig()

	if err != nil {
		err = fmt.Errorf("get LoggerConfig: %w", err)
		panic(err)
	}

	return conf
}
