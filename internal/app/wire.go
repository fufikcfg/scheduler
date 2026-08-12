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

	// TODO: Убраться, ато пиздец
	registry := handler.NewHandlerRegistry()
	registry.Register("shell", handler.NewShellHandler(appLogger))

	// TODO: Добавить конфиг для всей этой хуеты
	heap := minheap.NewTaskHeap()
	jobs := make(chan *domain.Task, 100)
	syncLoop := loops.NewSyncLoop(ctx, 5, lite, heap, appLogger)
	schedulerLoop := loops.NewSchedulerLoop(ctx, heap, appLogger, jobs)
	w := workers.NewWorker(ctx, appLogger, jobs, registry)

	go syncLoop.Start()
	go schedulerLoop.Start()
	w.Start(3)

	return &App{
		logger: appLogger,
		server: httpServer,
	}, nil
}
