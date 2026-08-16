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
