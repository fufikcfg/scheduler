package logger

import (
	"context"
	"fmt"
	"os"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/ctxkey"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const FormatConsole = "console"

type Logger struct {
	*zap.Logger
}

type Bundle struct {
	Runtime *Logger
	API     *Logger

	runtimeFile *rotatingFile
	apiFile     *rotatingFile
}

func NewBundle(cfg config.LoggerConfig) (*Bundle, error) {
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(cfg.Path, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	runtimeFile, err := newRotatingFile(cfg.Path, cfg.AppName, kindRuntime, cfg.MaxBytes)
	if err != nil {
		return nil, err
	}
	apiFile, err := newRotatingFile(cfg.Path, cfg.AppName, kindAPI, cfg.MaxBytes)
	if err != nil {
		_ = runtimeFile.Close()
		return nil, err
	}

	stdout := zapcore.Lock(zapcore.AddSync(nopSyncWriter{os.Stdout}))

	opts := []zap.Option{}
	if cfg.Format == FormatConsole {
		opts = append(opts, zap.AddCaller())
	}

	runtimeLogger := zap.New(zapcore.NewTee(
		newCore(cfg.Format, level, stdout),
		newCore(cfg.Format, level, zapcore.AddSync(runtimeFile)),
	), opts...)
	apiLogger := zap.New(zapcore.NewTee(
		newCore(cfg.Format, level, stdout),
		newCore(cfg.Format, level, zapcore.AddSync(apiFile)),
	), opts...)

	return &Bundle{
		Runtime:     &Logger{Logger: runtimeLogger},
		API:         &Logger{Logger: apiLogger},
		runtimeFile: runtimeFile,
		apiFile:     apiFile,
	}, nil
}

func newCore(format string, level zapcore.LevelEnabler, out zapcore.WriteSyncer) zapcore.Core {
	if format == FormatConsole {
		enc := zapcore.NewConsoleEncoder(zapcore.EncoderConfig{
			TimeKey:          "T",
			LevelKey:         "L",
			NameKey:          "N",
			CallerKey:        "C",
			MessageKey:       "M",
			StacktraceKey:    "S",
			LineEnding:       zapcore.DefaultLineEnding,
			EncodeLevel:      zapcore.CapitalLevelEncoder,
			EncodeTime:       zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000"),
			EncodeDuration:   zapcore.StringDurationEncoder,
			EncodeCaller:     zapcore.ShortCallerEncoder,
			ConsoleSeparator: "\t",
		})
		return zapcore.NewCore(enc, out, level)
	}
	return newStandardCore(level, out)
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
