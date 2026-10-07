package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	go func() {
		first := true
		for sig := range sigCh {
			if first {
				first = false
				// Пишем в stderr напрямую — zap Lock(stdout) может быть занят консолью.
				fmt.Fprintf(os.Stderr, "\nreceived %v, shutting down (Ctrl+C again to force exit)\n", sig)
				cancel()
				continue
			}
			fmt.Fprintln(os.Stderr, "force exit")
			os.Exit(1)
		}
	}()

	return Run(ctx)
}

// closeTimeout — верхняя граница ожидания graceful stop (scheduler/sync/workers).
const closeTimeout = 35 * time.Second
