package app

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

// App TODO: Добавить конфиг для настройки всякой хуйни типа воркеров лупов и тд
type App struct {
	logger *logger.Logger
	server *server.Server
}

func (a *App) Run(ctx context.Context) error {
	a.logger.Info("starting server")
	return a.server.Run(ctx)
}

func (a *App) Close() {
	a.logger.Info("stopping server")
	_ = a.logger.Sync()
}
