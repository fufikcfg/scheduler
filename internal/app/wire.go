package app

import (
	"fmt"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

func NewApp() (*App, error) {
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

	return &App{
		logger: appLogger,
		server: httpServer,
	}, nil
}
