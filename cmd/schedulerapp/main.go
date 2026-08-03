package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/fufikcfg/scheduler/internal/app"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	application, err := app.NewApp(ctx)
	if err != nil {
		fmt.Printf("failed to initialize scheduler app: %v\n", err)
		os.Exit(1)
	}

	defer application.Close()
	if err := application.Run(ctx); err != nil {
		fmt.Printf("failed to start scheduler app: %v\n", err)
		os.Exit(1)
	}
}
