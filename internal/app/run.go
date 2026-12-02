package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/fufikcfg/scheduler/internal/logger"
)

func Run(ctx context.Context) error {
	application, err := NewApp(ctx)
	if err != nil {
		err = fmt.Errorf("failed to initialize scheduler app: %w", err)
		// В режиме службы stderr никто не увидит — дублируем в startup.log.
		logger.LogStartupError(err)
		return err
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
				_, _ = fmt.Fprintf(os.Stderr, "\nreceived %v, shutting down (Ctrl+C again to force exit)\n", sig)
				cancel()
				continue
			}
			_, _ = fmt.Fprintln(os.Stderr, "force exit")
			os.Exit(1)
		}
	}()

	return Run(ctx)
}
