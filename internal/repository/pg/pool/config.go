package pool

import (
	"fmt"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/settings"
)

type Config struct {
	Host     string `xml:"DB_HOST" env:"DB_HOST"`
	Port     string `xml:"DB_PORT" env:"DB_PORT" env-default:"5432"`
	User     string `xml:"DB_USER" env:"DB_USER"`
	Password string `xml:"DB_PASSWORD" env:"DB_PASSWORD"`
	Database string `xml:"DB_NAME" env:"DB_NAME"`
	Timeout  string `xml:"DB_TIMEOUT" env:"DB_TIMEOUT"`
}

func NewConfig() (Config, error) {
	var config Config
	if err := settings.Read(&config, "db"); err != nil {
		return Config{}, fmt.Errorf("db config: %w", err)
	}
	if err := config.validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("failed to initialize db config: %w", err))
	}
	return config
}

func (c Config) OpTimeout() time.Duration {
	d, _ := time.ParseDuration(strings.TrimSpace(c.Timeout))
	return d
}

func (c Config) ConnString() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
	)
}

func (c Config) validate() error {
	if strings.TrimSpace(c.Host) == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if strings.TrimSpace(c.User) == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if strings.TrimSpace(c.Password) == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	if strings.TrimSpace(c.Database) == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	if strings.TrimSpace(c.Timeout) == "" {
		return fmt.Errorf("DB_TIMEOUT is required")
	}
	if _, err := time.ParseDuration(strings.TrimSpace(c.Timeout)); err != nil {
		return fmt.Errorf("DB_TIMEOUT: %w", err)
	}
	return nil
}
