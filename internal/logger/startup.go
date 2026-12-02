package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fufikcfg/viperr"
)

const (
	startupLogName     = "startup.log"
	startupLogMaxBytes = 1 << 20
)

var startupMu sync.Mutex

// StartupLogPath — расположение аварийного лога запуска. Он всегда лежит в
// <appdir>/logs, независимо от LOGGER_PATH: именно сюда пишутся ошибки,
// случившиеся до того, как основной логгер смог подняться (битый конфиг,
// недоступная БД и т.п.).
func StartupLogPath() string {
	dir, err := viperr.ResolveAppDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "logs", startupLogName)
}

// LogStartupError дописывает ошибку запуска в startup.log. Сама не падает и
// не возвращает ошибку: это последний рубеж, некуда репортить дальше.
func LogStartupError(err error) {
	path := StartupLogPath()
	if path == "" {
		return
	}

	startupMu.Lock()
	defer startupMu.Unlock()

	if st, statErr := os.Stat(path); statErr == nil && st.Size() > startupLogMaxBytes {
		_ = os.Truncate(path, 0)
	}
	if mkErr := os.MkdirAll(filepath.Dir(path), 0o755); mkErr != nil {
		return
	}
	f, openErr := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if openErr != nil {
		return
	}
	defer func() { _ = f.Close() }()

	_, _ = fmt.Fprintf(f, "[%s][Error]: message = startup failed | error = %s\r\n",
		time.Now().Format("2006/01/02 15:04:05"), sanitize(err.Error()))
}
