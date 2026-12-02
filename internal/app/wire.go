package app

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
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
	heap := minheap.NewTaskHeap()
	jobs := make(chan *domain.Task, cfg.App.JobBuffer)

	registry := handler.NewHandlerRegistry()
	tasksModule, err := tasks.NewHTTPModule(db, heap, registry, apiConfig)
	if err != nil {
		err = fmt.Errorf("failed to initialize tasks module: %w", err)
		runtimeLog.Error("startup failed", zap.Error(err))
		return nil, err
	}

	eventRegistry := obshandlers.NewHandlerRegistry(runtimeLog)
	eventRegistry.Register(events.EventTaskStarted, obshandlers.NewTaskStartedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskFinished, obshandlers.NewTaskFinishedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskFailed, obshandlers.NewTaskFailedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskInterrupted, obshandlers.NewTaskInterruptedHandler(tasksModule.Service, runtimeLog))
	eventRegistry.Register(events.EventTaskUnsupported, obshandlers.NewTaskUnsupportedHandler(tasksModule.Service, runtimeLog))
	obs := loops.NewObserver(eventRegistry, runtimeLog)

	registry.Register("shell", handler.NewShellHandler())
	registry.Register("http", handler.NewHTTPHandler())

	httpServer := server.NewServer(
		cfg.Server,
		apiConfig,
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
		worker:       workers.NewWorker(runtimeLog, jobs, registry, obs, cfg.App.WorkerLimit, cfg.App.ShutdownGrace),
		syncLoop:     loops.NewSyncLoop(cfg.App.SyncLoop, cfg.App.LockTimeout, tasksModule.Service, heap, runtimeLog),
		scheduler:    loops.NewSchedulerLoop(heap, runtimeLog, jobs, tasksModule.Service),
		observer:     obs,
		pool:         db,
		closeTimeout: cfg.Server.ShutdownTimeout + cfg.App.ShutdownGrace + 5*time.Second,
	}
	ok = true
	return application, nil
}
