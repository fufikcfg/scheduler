package logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fufikcfg/scheduler/internal/bootstrap"
	"github.com/fufikcfg/scheduler/internal/ctxkey"
	"github.com/fufikcfg/scheduler/internal/utils/pathutil"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
	file *os.File
}

func NewLogger(config Config) (*Logger, error) {
	zapLevel := zap.NewAtomicLevel()
	if err := zapLevel.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, fmt.Errorf("failed to unmarshal level: %w", err)
	}

	baseDir, err := bootstrap.ResolveWorkDir()
	if err != nil {
		return nil, fmt.Errorf("resolve work dir: %w", err)
	}
	logDir := pathutil.Resolve(config.Path, baseDir)

	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	timestamp := time.Now().UTC().Format("02.01.2006")
	logFilePath := filepath.Join(
		logDir,
		fmt.Sprintf("%s.log", timestamp),
	)

	logFIle, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")

	zapEncoder := zapcore.NewConsoleEncoder(zapConfig)
	core := zapcore.NewTee(
		zapcore.NewCore(zapEncoder, zapcore.AddSync(os.Stdout), zapLevel),
		zapcore.NewCore(zapEncoder, zapcore.AddSync(logFIle), zapLevel),
	)

	zapLogger := zap.New(core, zap.AddCaller())

	return &Logger{
		Logger: zapLogger,
		file:   logFIle,
	}, nil
}

func FromContext(ctx context.Context) *Logger {
	logger, ok := ctx.Value(ctxkey.Logger).(*Logger)
	if !ok {
		zap.L().Error("logger not in context, use default logger")
		return &Logger{Logger: zap.NewNop()}
	}
	return logger
}

func (l *Logger) Close() {
	if err := l.file.Close(); err != nil {
		fmt.Println("failed to close logger:%w", err)
	}
}
