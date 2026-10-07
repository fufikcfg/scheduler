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
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"github.com/fufikcfg/scheduler/internal/workers"
)

func NewApp(ctx context.Context) (*App, error) {
	appConfig := NewConfigMust()

	logCfg := logger.NewConfigMust()
	logCfg.AppName = appConfig.Name
	logBundle, err := logger.NewBundle(logCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	runtimeLog := logBundle.Runtime
	apiLog := logBundle.API

	db, err := pool.NewConnectionPool(ctx, pool.NewConfigMust())
	if err != nil {
		logBundle.Close()
		return nil, fmt.Errorf("failed to initialize postgres connection pool: %w", err)
	}

	apiConfig := server.NewAPIConfigMust()
	heap := minheap.NewTaskHeap()
	jobs := make(chan *domain.Task, appConfig.JobBuffer)

	registry := handler.NewHandlerRegistry()
	tasksModule, err := tasks.NewHTTPModule(db, heap, registry, apiConfig)
	if err != nil {
		db.Close()
		logBundle.Close()
		return nil, fmt.Errorf("failed to initialize tasks module: %w", err)
	}

	eventRegistry := obshandlers.NewHandlerRegistry(runtimeLog)
	eventRegistry.Register(events.EventTaskStarted, obshandlers.NewTaskStartedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskFinished, obshandlers.NewTaskFinishedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskFailed, obshandlers.NewTaskFailedHandler(tasksModule.Service, runtimeLog))
	obs := loops.NewObserver(eventRegistry, runtimeLog)

	registry.Register("shell", handler.NewShellHandler(runtimeLog, obs))
	registry.Register("http", handler.NewHTTPHandler(runtimeLog, obs))

	httpServer := server.NewServer(
		server.NewConfigMust(),
		apiConfig,
		apiLog,
		middleware.AuthConfig{
			APIKey:   appConfig.Key,
			AllowIPs: middleware.ParseAllowIPs(appConfig.AllowIP),
		},
	)
	httpServer.Router().RegisterRoutes(
		tasksModule.Routes,
	)

	syncLoop := loops.NewSyncLoop(ctx, appConfig.SyncLoop, appConfig.LockTimeout, tasksModule.Service, heap, runtimeLog)
	schedulerLoop := loops.NewSchedulerLoop(heap, runtimeLog, jobs, tasksModule.Service)
	w := workers.NewWorker(runtimeLog, jobs, registry, obs, appConfig.WorkerLimit)

	go obs.Listen()
	go syncLoop.Start()
	go schedulerLoop.Start(ctx)
	w.Start(ctx)

	return &App{
		logBundle: logBundle,
		logger:    runtimeLog,
		server:    httpServer,
		worker:    w,
		syncLoop:  syncLoop,
		scheduler: schedulerLoop,
		observer:  obs,
		pool:      db,
	}, nil
}
