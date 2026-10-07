package server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Addr            string        `envconfig:"URL" required:"true"`
	ShutdownTimeout time.Duration `envconfig:"HTTP_TIMEOUT" required:"true"`
}

// APIConfig. MaxLimit 0 = без верхней границы для ?limit=
type APIConfig struct {
	MaxLimit int `envconfig:"MAX_LIMIT"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("APP_SERVER", &config); err != nil {
		return Config{}, fmt.Errorf("could not process app env: %w", err)
	}
	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err := fmt.Errorf("could not create config: %w", err)
		panic(err)
	}

	return config
}

func NewAPIConfig() (APIConfig, error) {
	var config APIConfig
	if err := envconfig.Process("APP_API", &config); err != nil {
		return APIConfig{}, fmt.Errorf("could not process app api env: %w", err)
	}
	if config.MaxLimit < 0 {
		config.MaxLimit = 0
	}
	return config, nil
}

func NewAPIConfigMust() APIConfig {
	config, err := NewAPIConfig()
	if err != nil {
		panic(fmt.Errorf("could not create api config: %w", err))
	}
	return config
}
