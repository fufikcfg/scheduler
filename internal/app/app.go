package app

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"github.com/fufikcfg/scheduler/internal/workers"
)

type App struct {
	config *Config
	logger *logger.Logger
	server *server.Server
	worker *workers.Worker
	pool   pool.Pool
}

func (a *App) Run(ctx context.Context) error {
	a.logger.Info("starting server")
	return a.server.Run(ctx)
}

func (a *App) Close() {
	a.logger.Info("stopping server")
	a.worker.Stop()
	if a.pool != nil {
		a.pool.Close()
	}
	_ = a.logger.Sync()
}
