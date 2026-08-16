package app

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Key          string        `envconfig:"KEY" required:"true"`
	SyncLoop     time.Duration `envconfig:"SYNC_LOOP" required:"true"`
	WorkerLimit  int           `envconfig:"WORKER_LIMIT" required:"true"`
	ChanJobLimit int           `envconfig:"CHAN_JOB_LIMIT" required:"true"`
	Timezone     string        `envconfig:"TIMEZONE" required:"true" default:"Europe/Moscow"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("APP", &config); err != nil {
		return Config{}, fmt.Errorf("env app vars: %w", err)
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
