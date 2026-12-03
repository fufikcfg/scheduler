package app

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/loops"
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"github.com/fufikcfg/scheduler/internal/workers"
)

type App struct {
	logBundle    *logger.Bundle
	logger       *logger.Logger
	server       *server.Server
	worker       *workers.Worker
	syncLoop     *loops.SyncLoop
	scheduler    *loops.SchedulerLoop
	bus          *events.Bus
	pool         pool.Pool
	closeTimeout time.Duration
	started      atomic.Bool
}

func (a *App) Run(ctx context.Context) error {
	if err := a.server.Listen(); err != nil {
		return err
	}

	a.started.Store(true)
	go a.bus.Listen()
	go a.syncLoop.Start(ctx)
	go a.scheduler.Start(ctx)
	a.worker.Start(ctx)

	a.logger.Info("starting server")
	return a.server.Run(ctx)
}

func (a *App) Close() {
	_, _ = fmt.Fprintln(os.Stderr, "stopping application")

	done := make(chan struct{})
	go func() {
		defer close(done)
		if a.started.Load() {
			if a.scheduler != nil {
				a.scheduler.Wait()
			}
			if a.syncLoop != nil {
				a.syncLoop.Wait()
			}
			if a.worker != nil {
				a.worker.Stop()
			}
			if a.bus != nil {
				a.bus.Stop()
			}
		}
		if a.pool != nil {
			a.pool.Close()
		}
		if a.logBundle != nil {
			a.logBundle.Close()
		}
	}()

	select {
	case <-done:
	case <-time.After(a.closeTimeout):
		_, _ = fmt.Fprintf(os.Stderr, "graceful stop timed out after %s\n", a.closeTimeout)
	}
}
