package app

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type App struct {
	logger *logger.Logger
	server *server.Server
}

func (a *App) Run(ctx context.Context) error {
	a.logger.Info("Starting server")
	return a.server.Run(ctx)
}

func (a *App) Close() {
	a.logger.Info("Stopping server")

	_ = a.logger.Sync()
}
