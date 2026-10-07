package logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Level     string `envconfig:"LEVEL" required:"true"`
	Path      string `envconfig:"PATH" default:"logs"`
	MaxSizeMB int    `envconfig:"MAX_SIZE_MB" default:"10"`
	AppName   string // from APP_NAME, set by caller
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("LOGGER", &config); err != nil {
		return Config{}, fmt.Errorf("env logger vars: %w", err)
	}
	if config.Path == "" {
		config.Path = "logs"
	}
	if config.MaxSizeMB <= 0 {
		config.MaxSizeMB = 10
	}
	if config.AppName == "" {
		config.AppName = "scheduler"
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("failed to initialize config: %w", err)
		panic(err)
	}

	return config
}

func (c Config) maxSizeBytes() int64 {
	return int64(c.MaxSizeMB) * 1024 * 1024
}
