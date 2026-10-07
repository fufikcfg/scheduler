package app

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/fufikcfg/scheduler/internal/bootstrap"
)

func Run(ctx context.Context) error {
	if err := bootstrap.LoadEnv(); err != nil {
		return err
	}

	application, err := NewApp(ctx)
	if err != nil {
		return fmt.Errorf("failed to initialize scheduler app: %w", err)
	}
	defer application.Close()

	return application.Run(ctx)
}

func RunInteractive() error {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	return Run(ctx)
}
