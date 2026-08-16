package app

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/loops"
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/handler"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"github.com/fufikcfg/scheduler/internal/workers"
)

func NewApp(ctx context.Context) (*App, error) {
	appLogger, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	lite, err := sqlite.NewConnectionSQLite(sqlite.NewConfigMust())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize sqlite connection: %w", err)
	}

	tasksModule, _ := tasks.NewHTTPModule(lite)

	httpServer := server.NewServer(server.NewConfigMust(), appLogger)
	httpServer.Router().RegisterRoutes(
		tasksModule.Routes,
	)

	// TODO: Перенести в модуль в будущем
	registry := handler.NewHandlerRegistry()
	registry.Register("shell", handler.NewShellHandler(appLogger))

	appConfig := NewConfigMust()
	heap := minheap.NewTaskHeap()
	jobs := make(chan *domain.Task, appConfig.ChanJobLimit)
	syncLoop := loops.NewSyncLoop(ctx, appConfig.SyncLoop, lite, heap, appLogger)
	schedulerLoop := loops.NewSchedulerLoop(ctx, heap, appLogger, jobs)
	w := workers.NewWorker(appLogger, jobs, registry, appConfig.WorkerLimit)

	go syncLoop.Start()
	go schedulerLoop.Start()
	w.Start(ctx)

	return &App{
		logger: appLogger,
		server: httpServer,
		worker: w,
	}, nil
}
