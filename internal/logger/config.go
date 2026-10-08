package logger

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/fufikcfg/scheduler/internal/settings"
)

const (
	FormatInline  = "inline"
	FormatConsole = "console"
)

type Config struct {
	Level     string `xml:"LOGGER_LEVEL" env:"LOGGER_LEVEL"`
	Path      string `xml:"LOGGER_PATH" env:"LOGGER_PATH" env-default:"logs"`
	MaxSizeMB string `xml:"LOGGER_MAX_SIZE_MB" env:"LOGGER_MAX_SIZE_MB" env-default:"10"`
	Format  string `xml:"LOGGER_FORMAT" env:"LOGGER_FORMAT" env-default:"inline"`
	AppName string // из APP_NAME (секция <app> / .env) — префикс имени файла лога
}

func NewConfig() (Config, error) {
	var config Config
	if err := settings.Read(&config, "logs"); err != nil {
		return Config{}, fmt.Errorf("logger config: %w", err)
	}
	// APP_NAME лежит в секции <app>, не в <logs>
	var appName struct {
		Name string `xml:"APP_NAME" env:"APP_NAME" env-default:"scheduler"`
	}
	if err := settings.Read(&appName, "app"); err != nil {
		return Config{}, fmt.Errorf("logger app name: %w", err)
	}
	config.AppName = appName.Name

	if err := config.normalize(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("failed to initialize logger config: %w", err))
	}
	return config
}

func (c *Config) normalize() error {
	if strings.TrimSpace(c.Level) == "" {
		return fmt.Errorf("LOGGER_LEVEL is required")
	}
	if c.Path == "" {
		c.Path = "logs"
	}
	if c.AppName == "" {
		c.AppName = "scheduler"
	}
	c.Format = strings.ToLower(strings.TrimSpace(c.Format))
	if c.Format == "" {
		c.Format = FormatInline
	}
	switch c.Format {
	case FormatInline, FormatConsole:
	default:
		return fmt.Errorf("LOGGER_FORMAT must be %q or %q, got %q", FormatInline, FormatConsole, c.Format)
	}
	if _, err := c.maxSizeBytes(); err != nil {
		return err
	}
	return nil
}

func (c Config) maxSizeBytes() (int64, error) {
	raw := strings.TrimSpace(strings.ToUpper(c.MaxSizeMB))
	if raw == "" {
		return 10 * 1024 * 1024, nil
	}

	mult := int64(1)
	switch {
	case strings.HasSuffix(raw, "G"):
		mult = 1024 * 1024 * 1024
		raw = strings.TrimSuffix(raw, "G")
	case strings.HasSuffix(raw, "M"):
		mult = 1024 * 1024
		raw = strings.TrimSuffix(raw, "M")
	case strings.HasSuffix(raw, "K"):
		mult = 1024
		raw = strings.TrimSuffix(raw, "K")
	default:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("LOGGER_MAX_SIZE_MB: %w", err)
		}
		if n <= 0 {
			n = 10
		}
		return n * 1024 * 1024, nil
	}

	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("LOGGER_MAX_SIZE_MB: %w", err)
	}
	if n <= 0 {
		return 10 * 1024 * 1024, nil
	}
	return n * mult, nil
}
