package sqlite

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	File string `envconfig:"FILE" required:"true"`
}

func NewConfig() (Config, error) {
	var cfg Config

	if err := envconfig.Process("DB", &cfg); err != nil {
		return Config{}, fmt.Errorf("error loading config sqlite: %w", err)
	}

	return cfg, nil
}

func NewConfigMust() Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("error loading config: %w", err))
	}

	return cfg
}
