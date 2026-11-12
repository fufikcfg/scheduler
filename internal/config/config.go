package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/dotenv"
	"github.com/fufikcfg/scheduler/internal/utils/pathutil"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App    AppConfig
	DB     DBConfig
	Server ServerConfig
	Logger LoggerConfig
	AppDir string
}

type AppConfig struct {
	Key           string        `xml:"APP_KEY" env:"APP_KEY"`
	AllowIP       string        `xml:"APP_ALLOW_IP" env:"APP_ALLOW_IP"`
	Name          string        `xml:"APP_NAME" env:"APP_NAME" env-default:"scheduler"`
	SyncLoop      time.Duration `xml:"APP_SYNC_LOOP" env:"APP_SYNC_LOOP"`
	LockTimeout   time.Duration `xml:"APP_LOCK_TIMEOUT" env:"APP_LOCK_TIMEOUT" env-default:"5m"`
	WorkerLimit   int           `xml:"APP_WORKER_LIMIT" env:"APP_WORKER_LIMIT"`
	JobBuffer     int           `xml:"APP_JOB_BUFFER" env:"APP_JOB_BUFFER"`
	Timezone      string        `xml:"APP_TIMEZONE" env:"APP_TIMEZONE" env-default:"Europe/Moscow"`
	APIMaxLimit   int           `xml:"APP_API_MAX_LIMIT" env:"APP_API_MAX_LIMIT"`
	ShutdownGrace time.Duration `xml:"APP_SHUTDOWN_GRACE" env:"APP_SHUTDOWN_GRACE" env-default:"30s"`
}

type DBConfig struct {
	Host     string        `xml:"DB_HOST" env:"DB_HOST"`
	Port     string        `xml:"DB_PORT" env:"DB_PORT" env-default:"5432"`
	User     string        `xml:"DB_USER" env:"DB_USER"`
	Password string        `xml:"DB_PASSWORD" env:"DB_PASSWORD"`
	Database string        `xml:"DB_NAME" env:"DB_NAME"`
	Timeout  time.Duration `xml:"DB_TIMEOUT" env:"DB_TIMEOUT"`
}

type ServerConfig struct {
	Addr            string        `xml:"APP_SERVER_URL" env:"APP_SERVER_URL"`
	Port            string        `xml:"APP_SERVER_PORT" env:"APP_SERVER_PORT"`
	ShutdownTimeout time.Duration `xml:"APP_SERVER_HTTP_TIMEOUT" env:"APP_SERVER_HTTP_TIMEOUT"`
}

type LoggerConfig struct {
	Level    string `xml:"LOGGER_LEVEL" env:"LOGGER_LEVEL"`
	Path     string `xml:"LOGGER_PATH" env:"LOGGER_PATH" env-default:"logs"`
	MaxSize  string `xml:"LOGGER_MAX_SIZE_MB" env:"LOGGER_MAX_SIZE_MB" env-default:"10"`
	Format   string `xml:"LOGGER_FORMAT" env:"LOGGER_FORMAT" env-default:"inline"`
	AppName  string
	MaxBytes int64
}

func Load() (Config, error) {
	dir, err := ResolveAppDir()
	if err != nil {
		return Config{}, fmt.Errorf("resolve app dir: %w", err)
	}

	envPath := filepath.Join(dir, ".env")
	if info, statErr := os.Stat(envPath); statErr == nil && !info.IsDir() {
		if err := dotenv.Load(envPath); err != nil {
			return Config{}, fmt.Errorf("load .env: %w", err)
		}
	}

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, fmt.Errorf("read env: %w", err)
	}

	if xmlPath := settingsXMLPath(dir); xmlPath != "" {
		if err := applyXMLUnset(xmlPath, &cfg); err != nil {
			return Config{}, err
		}
	}

	cfg.AppDir = dir
	cfg.Logger.AppName = cfg.App.Name
	cfg.Logger.Path = pathutil.Resolve(cfg.Logger.Path, dir)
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
		c.Logger.Path = pathutil.Resolve("logs", c.AppDir)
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
