package logger

import (
	"context"
	"fmt"
	"os"

	"github.com/fufikcfg/scheduler/internal/bootstrap"
	"github.com/fufikcfg/scheduler/internal/ctxkey"
	"github.com/fufikcfg/scheduler/internal/utils/pathutil"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
}

type Bundle struct {
	Runtime *Logger
	API     *Logger

	runtimeFile *rotatingFile
	apiFile     *rotatingFile
}

func NewBundle(config Config) (*Bundle, error) {
	level, err := parseLevel(config.Level)
	if err != nil {
		return nil, err
	}

	baseDir, err := bootstrap.ResolveWorkDir()
	if err != nil {
		return nil, fmt.Errorf("resolve work dir: %w", err)
	}
	logDir := pathutil.Resolve(config.Path, baseDir)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	runtimeFile, err := newRotatingFile(logDir, config.AppName, kindRuntime, config.maxSizeBytes())
	if err != nil {
		return nil, err
	}
	apiFile, err := newRotatingFile(logDir, config.AppName, kindAPI, config.maxSizeBytes())
	if err != nil {
		_ = runtimeFile.Close()
		return nil, err
	}

	// Lock + no-op Sync: на Windows Sync(stdout) / блокировка консоли
	// может подвесить shutdown и «съесть» обработку Ctrl+C.
	stdout := zapcore.Lock(zapcore.AddSync(nopSyncWriter{os.Stdout}))

	runtimeLogger := zap.New(zapcore.NewTee(
		newStandardCore(level, stdout),
		newStandardCore(level, zapcore.AddSync(runtimeFile)),
	))
	apiLogger := zap.New(zapcore.NewTee(
		newStandardCore(level, stdout),
		newStandardCore(level, zapcore.AddSync(apiFile)),
	))

	return &Bundle{
		Runtime:     &Logger{Logger: runtimeLogger},
		API:         &Logger{Logger: apiLogger},
		runtimeFile: runtimeFile,
		apiFile:     apiFile,
	}, nil
}

func parseLevel(raw string) (zapcore.Level, error) {
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(raw)); err != nil {
		return level, fmt.Errorf("failed to unmarshal level: %w", err)
	}
	return level, nil
}

func FromContext(ctx context.Context) *Logger {
	logger, ok := ctx.Value(ctxkey.Logger).(*Logger)
	if !ok || logger == nil {
		return &Logger{Logger: zap.NewNop()}
	}
	return logger
}

func (b *Bundle) Sync() error {
	var first error
	if b.Runtime != nil {
		if err := b.Runtime.Sync(); err != nil && first == nil {
			first = err
		}
	}
	if b.API != nil {
		if err := b.API.Sync(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (b *Bundle) Close() {
	if b.runtimeFile != nil {
		_ = b.runtimeFile.Sync()
		_ = b.runtimeFile.Close()
	}
	if b.apiFile != nil {
		_ = b.apiFile.Sync()
		_ = b.apiFile.Close()
	}
}

type nopSyncWriter struct {
	w *os.File
}

func (n nopSyncWriter) Write(p []byte) (int, error) { return n.w.Write(p) }
func (n nopSyncWriter) Sync() error                 { return nil }

func (l *Logger) Critical(msg string, fields ...zap.Field) {
	if ce := l.Logger.Check(CriticalLevel, msg); ce != nil {
		ce.Write(fields...)
	}
}
