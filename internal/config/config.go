package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fufikcfg/viperr"
)

type Config struct {
	App    AppConfig
	DB     DBConfig
	Server ServerConfig
	Logger LoggerConfig
	AppDir string
}

type AppConfig struct {
	Key           string        `config:"APP_KEY"`
	AllowIP       string        `config:"APP_ALLOW_IP"`
	Name          string        `config:"APP_NAME,default=scheduler"`
	SyncLoop      time.Duration `config:"APP_SYNC_LOOP"`
	LockTimeout   time.Duration `config:"APP_LOCK_TIMEOUT,default=5m"`
	WorkerLimit   int           `config:"APP_WORKER_LIMIT"`
	JobBuffer     int           `config:"APP_JOB_BUFFER"`
	Timezone      string        `config:"APP_TIMEZONE,default=Europe/Moscow"`
	APIMaxLimit   int           `config:"APP_API_MAX_LIMIT"`
	ShutdownGrace time.Duration `config:"APP_SHUTDOWN_GRACE,default=30s"`
}

type DBConfig struct {
	Host     string        `config:"DB_HOST"`
	Port     string        `config:"DB_PORT,default=5432"`
	User     string        `config:"DB_USER"`
	Password string        `config:"DB_PASSWORD"`
	Database string        `config:"DB_NAME"`
	Timeout  time.Duration `config:"DB_TIMEOUT"`
}

type ServerConfig struct {
	Addr            string        `config:"APP_SERVER_URL"`
	Port            string        `config:"APP_SERVER_PORT"`
	ShutdownTimeout time.Duration `config:"APP_SERVER_HTTP_TIMEOUT"`
}

type LoggerConfig struct {
	Level    string `config:"LOGGER_LEVEL"`
	Path     string `config:"LOGGER_PATH,path,default=logs"`
	MaxSize  string `config:"LOGGER_MAX_SIZE_MB,default=10"`
	Format   string `config:"LOGGER_FORMAT,default=inline"`
	AppName  string
	MaxBytes int64
}

func Load() (Config, error) {
	dir, err := viperr.ResolveAppDir()
	if err != nil {
		return Config{}, fmt.Errorf("resolve app dir: %w", err)
	}

	cfg := Config{AppDir: dir}
	if err := viperr.Load(&cfg, dir); err != nil {
		return Config{}, err
	}

	cfg.Logger.AppName = cfg.App.Name
	if err := cfg.normalize(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) normalize() error {
	if strings.TrimSpace(c.App.Name) == "" {
		c.App.Name = "scheduler"
	}
	c.Logger.AppName = c.App.Name

	if c.App.SyncLoop <= 0 {
		return fmt.Errorf("APP_SYNC_LOOP is required")
	}
	if c.App.LockTimeout < 0 {
		return fmt.Errorf("APP_LOCK_TIMEOUT must be >= 0")
	}
	if c.App.WorkerLimit <= 0 {
		return fmt.Errorf("APP_WORKER_LIMIT must be > 0")
	}
	if c.App.JobBuffer <= 0 {
		return fmt.Errorf("APP_JOB_BUFFER must be > 0")
	}
	if c.App.APIMaxLimit < 0 {
		return fmt.Errorf("APP_API_MAX_LIMIT must be >= 0")
	}
	if c.App.ShutdownGrace < 0 {
		return fmt.Errorf("APP_SHUTDOWN_GRACE must be >= 0")
	}

	if strings.TrimSpace(c.DB.Host) == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if strings.TrimSpace(c.DB.Port) == "" {
		c.DB.Port = "5432"
	}
	if strings.TrimSpace(c.DB.User) == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if strings.TrimSpace(c.DB.Password) == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	if strings.TrimSpace(c.DB.Database) == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	if c.DB.Timeout <= 0 {
		return fmt.Errorf("DB_TIMEOUT is required")
	}

	if c.Server.ListenAddr() == "" {
		return fmt.Errorf("APP_SERVER_URL or APP_SERVER_PORT is required")
	}
	if c.Server.ShutdownTimeout <= 0 {
		return fmt.Errorf("APP_SERVER_HTTP_TIMEOUT is required")
	}

	if strings.TrimSpace(c.Logger.Level) == "" {
		return fmt.Errorf("LOGGER_LEVEL is required")
	}
	if c.Logger.Path == "" {
		c.Logger.Path = viperr.Resolve("logs", c.AppDir)
	}
	c.Logger.Format = strings.ToLower(strings.TrimSpace(c.Logger.Format))
	if c.Logger.Format == "" {
		c.Logger.Format = "inline"
	}
	switch c.Logger.Format {
	case "inline", "console":
	default:
		return fmt.Errorf("LOGGER_FORMAT must be %q or %q, got %q", "inline", "console", c.Logger.Format)
	}

	maxBytes, err := maxSizeBytes(c.Logger.MaxSize)
	if err != nil {
		return err
	}
	c.Logger.MaxBytes = maxBytes
	return nil
}

func (c ServerConfig) ListenAddr() string {
	if u := strings.TrimSpace(c.Addr); u != "" {
		return u
	}
	if p := strings.TrimSpace(c.Port); p != "" {
		return ":" + p
	}
	return ""
}

func (c DBConfig) ConnString() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
	)
}

func maxSizeBytes(raw string) (int64, error) {
	raw = strings.TrimSpace(strings.ToUpper(raw))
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
