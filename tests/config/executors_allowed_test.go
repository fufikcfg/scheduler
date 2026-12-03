package config_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/fufikcfg/scheduler/internal/config"
)

// baseEnv — минимальный набор переменных, при котором config.Load успешен.
const baseEnv = `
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
`

func unsetAll(t *testing.T) {
	t.Helper()
	unset(t,
		"APP_SYNC_LOOP", "APP_WORKER_LIMIT", "APP_JOB_BUFFER",
		"APP_SERVER_URL", "APP_SERVER_PORT", "APP_SERVER_HTTP_TIMEOUT",
		"APP_KEY", "APP_NAME", "APP_LOCK_TIMEOUT", "APP_ALLOW_IP", "APP_API_MAX_LIMIT",
		"APP_ALLOW_SHELL_TASKS", "APP_EXECUTORS_ALLOWED",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_TIMEOUT",
		"LOGGER_LEVEL", "LOGGER_PATH", "LOGGER_FORMAT", "LOGGER_MAX_SIZE_MB",
	)
}

func loadWithEnv(t *testing.T, extraEnv string) (config.Config, error) {
	t.Helper()
	restoreEnv(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), baseEnv+extraEnv)
	unsetAll(t)
	t.Chdir(dir)
	return config.Load()
}

func TestExecutorsAllowedFromDotEnv(t *testing.T) {
	cfg, err := loadWithEnv(t, `APP_EXECUTORS_ALLOWED={"shell":{"command":["php"]},"http":{}}`+"\n")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.App.ExecutorsAllowedSet {
		t.Fatal("ExecutorsAllowedSet = false, want true")
	}
	if _, ok := cfg.App.ExecutorsAllowed.Lookup("shell"); !ok {
		t.Fatal("shell must be allowed")
	}
	if _, ok := cfg.App.ExecutorsAllowed.Lookup("http"); !ok {
		t.Fatal("http must be allowed")
	}
	limits, _ := cfg.App.ExecutorsAllowed.Lookup("shell")
	if len(limits.Command) != 1 || limits.Command[0] != "php" {
		t.Fatalf("shell limits.Command = %v, want [php]", limits.Command)
	}
}

func TestExecutorsAllowedEmptyObjectAllowsEverything(t *testing.T) {
	cfg, err := loadWithEnv(t, "APP_EXECUTORS_ALLOWED={}\n")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.App.ExecutorsAllowedSet {
		t.Fatal("ExecutorsAllowedSet = false, want true for {}")
	}
	for _, taskType := range []string{"shell", "http", "anything"} {
		if _, ok := cfg.App.ExecutorsAllowed.Lookup(taskType); !ok {
			t.Fatalf("%s must be allowed under {}", taskType)
		}
	}
}

func TestExecutorsAllowedAbsentFallsBack(t *testing.T) {
	cfg, err := loadWithEnv(t, "")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.App.ExecutorsAllowedSet {
		t.Fatal("ExecutorsAllowedSet = true, want false when the option is absent")
	}
	//nolint:staticcheck // SA1019: тест сознательно проверяет дефолт deprecated-поля AllowShellTasks.
	if cfg.App.AllowShellTasks {
		t.Fatal("AllowShellTasks = true, want default false")
	}
}

func TestExecutorsAllowedInvalidJSONFailsLoad(t *testing.T) {
	_, err := loadWithEnv(t, "APP_EXECUTORS_ALLOWED={oops\n")
	if err == nil || !strings.Contains(err.Error(), "APP_EXECUTORS_ALLOWED") {
		t.Fatalf("Load() error = %v, want message mentioning APP_EXECUTORS_ALLOWED", err)
	}
}

func TestExecutorsAllowedUnknownFieldFailsLoad(t *testing.T) {
	// args сознательно не поддерживается: опечатка в политике должна
	// ронять загрузку конфига, а не молча игнорироваться.
	_, err := loadWithEnv(t, `APP_EXECUTORS_ALLOWED={"shell":{"args":["--force"]}}`+"\n")
	if err == nil || !strings.Contains(err.Error(), "APP_EXECUTORS_ALLOWED") {
		t.Fatalf("Load() error = %v, want message mentioning APP_EXECUTORS_ALLOWED", err)
	}
}

func TestExecutorsAllowedFromXML(t *testing.T) {
	restoreEnv(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), baseEnv)
	writeFile(t, filepath.Join(dir, "settings.xml"), `
<settings>
  <main>
    <app>
      <APP_EXECUTORS_ALLOWED>{"http":{}}</APP_EXECUTORS_ALLOWED>
    </app>
  </main>
</settings>
`)
	unsetAll(t)
	t.Chdir(dir)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.App.ExecutorsAllowedSet {
		t.Fatal("ExecutorsAllowedSet = false, want true from settings.xml")
	}
	if _, ok := cfg.App.ExecutorsAllowed.Lookup("shell"); ok {
		t.Fatal("shell must NOT be allowed when only http is listed")
	}
}
