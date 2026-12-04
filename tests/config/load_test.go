package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
)

func TestLoadPriority(t *testing.T) {
	restoreEnv(t)

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), `
APP_SYNC_LOOP=30s
APP_WORKER_LIMIT=2
APP_JOB_BUFFER=2
APP_SERVER_URL=127.0.0.1:8080
APP_SERVER_HTTP_TIMEOUT=30s
APP_KEY=from-dotenv
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=scheduler
DB_TIMEOUT=5s
LOGGER_LEVEL=info
LOGGER_PATH=logs
`)
	writeFile(t, filepath.Join(dir, "settings.xml"), `
<settings>
  <main>
    <app>
      <APP_KEY></APP_KEY>
      <APP_SYNC_LOOP>9m</APP_SYNC_LOOP>
      <APP_NAME>from-xml</APP_NAME>
      <APP_LOCK_TIMEOUT>2m</APP_LOCK_TIMEOUT>
    </app>
  </main>
  <service>
    <APP_SERVER_HTTP_TIMEOUT>10s</APP_SERVER_HTTP_TIMEOUT>
    <logs>
      <LOGGER_LEVEL>debug</LOGGER_LEVEL>
    </logs>
  </service>
</settings>
`)

	unset(t,
		"APP_SYNC_LOOP",
		"APP_WORKER_LIMIT",
		"APP_JOB_BUFFER",
		"APP_SERVER_URL",
		"APP_SERVER_PORT",
		"APP_SERVER_HTTP_TIMEOUT",
		"APP_KEY",
		"APP_NAME",
		"APP_LOCK_TIMEOUT",
		"APP_ALLOW_IP",
		"APP_API_MAX_LIMIT",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_TIMEOUT",
		"LOGGER_LEVEL",
		"LOGGER_PATH",
		"LOGGER_FORMAT",
		"LOGGER_MAX_SIZE_MB",
	)
	t.Chdir(dir)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.App.Key != "from-dotenv" {
		t.Fatalf("APP_KEY = %q, want from-dotenv (empty xml tag must not wipe .env)", cfg.App.Key)
	}
	if cfg.App.SyncLoop != 30*time.Second {
		t.Fatalf("APP_SYNC_LOOP = %s, want 30s from .env, not 9m from xml", cfg.App.SyncLoop)
	}
	if cfg.Server.ShutdownTimeout != 30*time.Second {
		t.Fatalf("APP_SERVER_HTTP_TIMEOUT = %s, want 30s from .env", cfg.Server.ShutdownTimeout)
	}
	if cfg.Logger.Level != "info" {
		t.Fatalf("LOGGER_LEVEL = %q, want info from .env", cfg.Logger.Level)
	}
	if cfg.App.Name != "from-xml" {
		t.Fatalf("APP_NAME = %q, want from-xml (xml fills a value absent from env)", cfg.App.Name)
	}
	if cfg.App.LockTimeout != 2*time.Minute {
		t.Fatalf("APP_LOCK_TIMEOUT = %s, want 2m from xml over the 5m default", cfg.App.LockTimeout)
	}
	if cfg.Logger.Path != filepath.Join(dir, "logs") {
		t.Fatalf("LOGGER_PATH = %q, want %q", cfg.Logger.Path, filepath.Join(dir, "logs"))
	}
	if cfg.AppDir != dir {
		t.Fatalf("AppDir = %q, want %q", cfg.AppDir, dir)
	}
}

func TestLoadProcessEnvBeatsDotEnv(t *testing.T) {
	restoreEnv(t)

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), `
APP_KEY=test-key
APP_SYNC_LOOP=30s
APP_WORKER_LIMIT=2
APP_JOB_BUFFER=2
APP_SERVER_URL=127.0.0.1:8080
APP_SERVER_HTTP_TIMEOUT=30s
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=scheduler
DB_TIMEOUT=5s
LOGGER_LEVEL=info
`)
	unset(t,
		"APP_SYNC_LOOP", "APP_WORKER_LIMIT", "APP_JOB_BUFFER",
		"APP_SERVER_URL", "APP_SERVER_PORT", "APP_SERVER_HTTP_TIMEOUT",
		"APP_KEY", "APP_NAME", "APP_LOCK_TIMEOUT", "APP_ALLOW_IP", "APP_API_MAX_LIMIT",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_TIMEOUT",
		"LOGGER_LEVEL", "LOGGER_PATH", "LOGGER_FORMAT", "LOGGER_MAX_SIZE_MB",
	)
	t.Setenv("APP_SYNC_LOOP", "2m")
	t.Chdir(dir)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.App.SyncLoop != 2*time.Minute {
		t.Fatalf("APP_SYNC_LOOP = %s, want 2m from the process environment", cfg.App.SyncLoop)
	}
}

func TestLoadXMLZeroDurationBeatsDefault(t *testing.T) {
	restoreEnv(t)

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), `
APP_KEY=test-key
APP_SYNC_LOOP=30s
APP_WORKER_LIMIT=2
APP_JOB_BUFFER=2
APP_SERVER_URL=127.0.0.1:8080
APP_SERVER_HTTP_TIMEOUT=30s
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=scheduler
DB_TIMEOUT=5s
LOGGER_LEVEL=info
`)
	writeFile(t, filepath.Join(dir, "settings.xml"), `
<settings>
  <main>
    <app>
      <APP_LOCK_TIMEOUT>0</APP_LOCK_TIMEOUT>
    </app>
  </main>
</settings>
`)
	unset(t,
		"APP_SYNC_LOOP", "APP_WORKER_LIMIT", "APP_JOB_BUFFER",
		"APP_SERVER_URL", "APP_SERVER_PORT", "APP_SERVER_HTTP_TIMEOUT",
		"APP_KEY", "APP_NAME", "APP_LOCK_TIMEOUT", "APP_ALLOW_IP", "APP_API_MAX_LIMIT",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_TIMEOUT",
		"LOGGER_LEVEL", "LOGGER_PATH", "LOGGER_FORMAT", "LOGGER_MAX_SIZE_MB",
	)
	t.Chdir(dir)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.App.LockTimeout != 0 {
		t.Fatalf("APP_LOCK_TIMEOUT = %s, want 0 from xml", cfg.App.LockTimeout)
	}
}

func TestLoadRequiresSyncLoop(t *testing.T) {
	restoreEnv(t)

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), `
APP_WORKER_LIMIT=2
APP_JOB_BUFFER=2
APP_SERVER_URL=127.0.0.1:8080
APP_SERVER_HTTP_TIMEOUT=30s
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=scheduler
DB_TIMEOUT=5s
LOGGER_LEVEL=info
`)
	unset(t,
		"APP_SYNC_LOOP", "APP_WORKER_LIMIT", "APP_JOB_BUFFER",
		"APP_SERVER_URL", "APP_SERVER_PORT", "APP_SERVER_HTTP_TIMEOUT",
		"APP_KEY", "APP_NAME", "APP_LOCK_TIMEOUT", "APP_ALLOW_IP",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_TIMEOUT",
		"LOGGER_LEVEL", "LOGGER_PATH", "LOGGER_FORMAT", "LOGGER_MAX_SIZE_MB",
	)
	t.Setenv("APP_API_MAX_LIMIT", "")
	t.Chdir(dir)

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "APP_SYNC_LOOP is required") {
		t.Fatalf("Load() error = %v, want APP_SYNC_LOOP is required", err)
	}
}

func restoreEnv(t *testing.T) {
	t.Helper()
	snapshot := os.Environ()
	t.Cleanup(func() {
		os.Clearenv()
		for _, kv := range snapshot {
			key, value, ok := strings.Cut(kv, "=")
			if !ok {
				continue
			}
			_ = os.Setenv(key, value)
		}
	})
}

func unset(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(strings.TrimSpace(body)+"\n"), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
