package app

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Key         string        `envconfig:"KEY"`
	AllowIP     string        `envconfig:"ALLOW_IP"`
	Name        string        `envconfig:"NAME" default:"scheduler"`
	SyncLoop    time.Duration `envconfig:"SYNC_LOOP" required:"true"`
	LockTimeout time.Duration `envconfig:"LOCK_TIMEOUT" default:"5m"`
	WorkerLimit int           `envconfig:"WORKER_LIMIT" required:"true"`
	JobBuffer   int           `envconfig:"JOB_BUFFER" required:"true"`
	Timezone    string        `envconfig:"TIMEZONE" required:"true" default:"Europe/Moscow"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("APP", &config); err != nil {
		return Config{}, fmt.Errorf("env app vars: %w", err)
	}
	if config.Name == "" {
		config.Name = "scheduler"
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
