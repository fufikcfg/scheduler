package logger_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

func TestInlineFormatSanitizesAndWritesFields(t *testing.T) {
	dir := t.TempDir()
	bundle, err := logger.NewBundle(config.LoggerConfig{
		Level:    "info",
		Path:     dir,
		Format:   "inline",
		AppName:  "scheduler",
		MaxBytes: 10 * 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}

	bundle.Runtime.Info("task executed\nsuccessfully\tnow\x07", zap.Int64("task_id", 3))
	bundle.Close()

	body := readLogs(t, dir, "runtime")
	if !strings.Contains(body, "][Info]: message = task executed successfully now") {
		t.Fatalf("line = %q", body)
	}
	if !strings.Contains(body, "task_id = 3") {
		t.Fatalf("missing field: %q", body)
	}
	if strings.Contains(body, "\x07") {
		t.Fatalf("control character leaked: %q", body)
	}
	// Перевод строки зависит от ОС: CRLF на Windows, LF на Unix (§5.5).
	if runtime.GOOS == "windows" {
		if !strings.Contains(body, "\r\n") {
			t.Fatalf("inline format ends with CRLF on Windows, got %q", body)
		}
	} else if strings.Contains(body, "\r\n") {
		t.Fatalf("inline format uses LF on Unix, got %q", body)
	}
}

func readLogs(t *testing.T, dir, kind string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "*_"+kind+".log"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatalf("no %s log in %s", kind, dir)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
