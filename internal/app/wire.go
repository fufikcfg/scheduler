package app

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/lifecycle"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/loops"
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
	"github.com/fufikcfg/scheduler/internal/schedule"
	"github.com/fufikcfg/scheduler/internal/tasks"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/executor"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"github.com/fufikcfg/scheduler/internal/workers"
	"go.uber.org/zap"
)

func NewApp(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	var closers []func()
	ok := false
	defer func() {
		if ok {
			return
		}
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
	}()

	logBundle, err := logger.NewBundle(cfg.Logger)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	closers = append(closers, logBundle.Close)
	runtimeLog := logBundle.Runtime
	apiLog := logBundle.API

	runtimeLog.Info("config loaded",
		zap.String("app_dir", cfg.AppDir),
		zap.String("addr", cfg.Server.ListenAddr()),
		zap.String("db", cfg.DB.Host+":"+cfg.DB.Port+"/"+cfg.DB.Database),
		zap.String("db_user", cfg.DB.User),
		zap.Duration("sync_loop", cfg.App.SyncLoop),
		zap.Int("worker_limit", cfg.App.WorkerLimit),
		zap.String("log_level", cfg.Logger.Level),
	)

	db, err := pool.NewConnectionPool(ctx, cfg.DB)
	if err != nil {
		err = fmt.Errorf("failed to initialize postgres connection pool: %w", err)
		runtimeLog.Error("startup failed", zap.Error(err))
		return nil, err
	}
	closers = append(closers, db.Close)

	apiConfig := server.NewAPIConfig(cfg.App.APIMaxLimit)
	heap := schedule.NewTaskQueue()
	jobs := make(chan *domain.Task, cfg.App.JobBuffer)

	registry := executor.NewRegistry()
	tasksModule, err := tasks.NewHTTPModule(db, heap, registry, apiConfig)
	if err != nil {
		err = fmt.Errorf("failed to initialize tasks module: %w", err)
		runtimeLog.Error("startup failed", zap.Error(err))
		return nil, err
	}

	eventRegistry := lifecycle.NewHandlerRegistry(runtimeLog)
	eventRegistry.Register(events.EventTaskStarted, lifecycle.NewTaskStartedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskFinished, lifecycle.NewTaskFinishedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskFailed, lifecycle.NewTaskFailedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskInterrupted, lifecycle.NewTaskInterruptedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskUnsupported, lifecycle.NewTaskUnsupportedHandler(tasksModule.Service, runtimeLog))
	bus := events.NewBus(eventRegistry, runtimeLog)

	if cfg.App.AllowShellTasks {
		registry.Register("shell", executor.NewShellExecutor())
	} else {
		runtimeLog.Info("shell executor is disabled (set APP_ALLOW_SHELL_TASKS=true to enable)")
	}
	registry.Register("http", executor.NewHTTPExecutor())

	httpServer := server.NewServer(
		cfg.Server,
		apiLog,
		middleware.AuthConfig{
			APIKey:   cfg.App.Key,
			AllowIPs: middleware.ParseAllowIPs(cfg.App.AllowIP),
		},
	)
	httpServer.Router().RegisterRoutes(tasksModule.Routes)

	application := &App{
		logBundle:    logBundle,
		logger:       runtimeLog,
		server:       httpServer,
		worker:       workers.NewWorker(runtimeLog, jobs, registry, bus, cfg.App.WorkerLimit, cfg.App.ShutdownGrace),
		syncLoop:     loops.NewSyncLoop(cfg.App.SyncLoop, cfg.App.LockTimeout, tasksModule.Service, heap, runtimeLog),
		scheduler:    loops.NewSchedulerLoop(heap, runtimeLog, jobs, tasksModule.Service),
		bus:          bus,
		pool:         db,
		closeTimeout: GracefulStopTimeout(cfg),
	}
	ok = true
	return application, nil
}

// GracefulStopTimeout — потолок ожидания graceful stop: HTTP-таймаут сервера
// плюс grace-период выполняющихся задач и запас 5 секунд. Одна точка расчёта
// для binary-режима (App.Close) и service-режима (Stop службы Windows).
func GracefulStopTimeout(cfg config.Config) time.Duration {
	return cfg.Server.ShutdownTimeout + cfg.App.ShutdownGrace + 5*time.Second
}
