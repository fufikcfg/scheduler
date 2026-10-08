package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/settings"
)

type Config struct {
	Key         string `xml:"APP_KEY" env:"APP_KEY"`
	AllowIP     string `xml:"APP_ALLOW_IP" env:"APP_ALLOW_IP"`
	Name        string `xml:"APP_NAME" env:"APP_NAME" env-default:"scheduler"`
	Bin         string `xml:"APP_BIN" env:"APP_BIN" env-default:"binary"`
	SyncLoop    string `xml:"APP_SYNC_LOOP" env:"APP_SYNC_LOOP"`
	LockTimeout string `xml:"APP_LOCK_TIMEOUT" env:"APP_LOCK_TIMEOUT" env-default:"5m"`
	WorkerLimit int    `xml:"APP_WORKER_LIMIT" env:"APP_WORKER_LIMIT"`
	JobBuffer   int    `xml:"APP_JOB_BUFFER" env:"APP_JOB_BUFFER"`
	Timezone    string `xml:"APP_TIMEZONE" env:"APP_TIMEZONE" env-default:"Europe/Moscow"`
	APIMaxLimit string `xml:"APP_API_MAX_LIMIT" env:"APP_API_MAX_LIMIT"`
}

func NewConfig() (Config, error) {
	var config Config
	if err := settings.Read(&config, "app"); err != nil {
		return Config{}, fmt.Errorf("app config: %w", err)
	}
	if err := config.validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("failed to initialize app config: %w", err))
	}
	return config
}

func (c Config) SyncLoopDuration() (time.Duration, error) {
	return parseDuration(c.SyncLoop, "APP_SYNC_LOOP")
}

func (c Config) LockTimeoutDuration() (time.Duration, error) {
	raw := strings.TrimSpace(c.LockTimeout)
	if raw == "" {
		raw = "5m"
	}
	return time.ParseDuration(raw)
}

func (c Config) APIMaxLimitValue() int {
	raw := strings.TrimSpace(c.APIMaxLimit)
	if raw == "" {
		return 0
	}
	var n int
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil || n < 0 {
		return 0
	}
	return n
}

func (c Config) validate() error {
	if c.Name == "" {
		c.Name = "scheduler"
	}
	if _, err := c.SyncLoopDuration(); err != nil {
		return err
	}
	if _, err := c.LockTimeoutDuration(); err != nil {
		return fmt.Errorf("APP_LOCK_TIMEOUT: %w", err)
	}
	if c.WorkerLimit <= 0 {
		return fmt.Errorf("APP_WORKER_LIMIT must be > 0")
	}
	if c.JobBuffer <= 0 {
		return fmt.Errorf("APP_JOB_BUFFER must be > 0")
	}
	return nil
}

func parseDuration(raw, name string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return d, nil
}
