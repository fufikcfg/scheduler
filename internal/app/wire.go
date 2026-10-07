package app

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/loops"
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/obshandlers"
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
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

	db, err := pool.NewConnectionPool(ctx, pool.NewConfigMust())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize postgres connection pool: %w", err)
	}

	appConfig := NewConfigMust()
	heap := minheap.NewTaskHeap()
	jobs := make(chan *domain.Task, appConfig.JobBuffer)

	registry := handler.NewHandlerRegistry()
	tasksModule, err := tasks.NewHTTPModule(db, heap, registry)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize tasks module: %w", err)
	}

	eventRegistry := obshandlers.NewHandlerRegistry(appLogger)
	eventRegistry.Register(events.EventTaskStarted, obshandlers.NewTaskStartedHandler(tasksModule.Service, appLogger))
	eventRegistry.Register(events.EventTaskFinished, obshandlers.NewTaskFinishedHandler(tasksModule.Service, appLogger))
	eventRegistry.Register(events.EventTaskFailed, obshandlers.NewTaskFailedHandler(tasksModule.Service, appLogger))
	obs := loops.NewObserver(ctx, eventRegistry, appLogger)

	registry.Register("shell", handler.NewShellHandler(appLogger, obs))
	registry.Register("http", handler.NewHTTPHandler(appLogger, obs))

	httpServer := server.NewServer(server.NewConfigMust(), appLogger)
	httpServer.Router().RegisterRoutes(
		tasksModule.Routes,
	)

	syncLoop := loops.NewSyncLoop(ctx, appConfig.SyncLoop, appConfig.LockTimeout, tasksModule.Service, heap, appLogger)
	schedulerLoop := loops.NewSchedulerLoop(heap, appLogger, jobs, tasksModule.Service)
	w := workers.NewWorker(appLogger, jobs, registry, obs, appConfig.WorkerLimit)

	go obs.Listen()
	go syncLoop.Start()
	go schedulerLoop.Start(ctx)
	w.Start(ctx)

	return &App{
		logger: appLogger,
		server: httpServer,
		worker: w,
		pool:   db,
	}, nil
}
