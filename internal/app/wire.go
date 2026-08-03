package app

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

func NewApp(ctx context.Context) (*App, error) {
	appLogger, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	tasksModule, _ := tasks.NewHTTPModule()
	httpServer := server.NewServer(server.NewConfigMust(), appLogger)

	httpServer.Router().RegisterRoutes(
		tasksModule.Routes,
	)

	return &App{
		logger: appLogger,
		server: httpServer,
	}, nil
}
