package server

import (
	"fmt"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/settings"
)

type Config struct {
	Addr            string `xml:"APP_SERVER_URL" env:"APP_SERVER_URL"`
	Port            string `xml:"APP_SERVER_PORT" env:"APP_SERVER_PORT"`
	ShutdownTimeout string `xml:"APP_SERVER_HTTP_TIMEOUT" env:"APP_SERVER_HTTP_TIMEOUT"`
}

type APIConfig struct {
	MaxLimit int
}

func NewConfig() (Config, error) {
	var config Config
	if err := settings.Read(&config, "service"); err != nil {
		return Config{}, fmt.Errorf("server config: %w", err)
	}
	if err := config.validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("failed to initialize server config: %w", err))
	}
	return config
}

func NewAPIConfig(maxLimit int) APIConfig {
	if maxLimit < 0 {
		maxLimit = 0
	}
	return APIConfig{MaxLimit: maxLimit}
}

func (c Config) ListenAddr() string {
	if u := strings.TrimSpace(c.Addr); u != "" {
		return u
	}
	if p := strings.TrimSpace(c.Port); p != "" {
		return ":" + p
	}
	return ""
}

func (c Config) ShutdownTimeoutDuration() (time.Duration, error) {
	raw := strings.TrimSpace(c.ShutdownTimeout)
	if raw == "" {
		return 0, fmt.Errorf("APP_SERVER_HTTP_TIMEOUT is required")
	}
	return time.ParseDuration(raw)
}

func (c Config) validate() error {
	if c.ListenAddr() == "" {
		return fmt.Errorf("APP_SERVER_URL or APP_SERVER_PORT is required")
	}
	if _, err := c.ShutdownTimeoutDuration(); err != nil {
		return err
	}
	return nil
}
