package tasks

import (
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
	"github.com/fufikcfg/scheduler/internal/schedule"
	"github.com/fufikcfg/scheduler/internal/tasks/executor"
	"github.com/fufikcfg/scheduler/internal/tasks/repository/pg"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/tasks/transport/http"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type HTTPModule struct {
	Routes  []server.Route
	Service *service.TasksService
}

func NewHTTPModule(
	db pool.Pool,
	heap *schedule.TaskQueue,
	handlers *executor.Registry,
	apiConfig server.APIConfig,
	allowedTypes []string,
) (*HTTPModule, error) {
	tasksRepo := pg.NewTasksRepository(db)
	tasksServ := service.NewTasksService(tasksRepo, heap, handlers)
	tasksHandler := taskshttp.NewTasksHandler(tasksServ, apiConfig, allowedTypes)
	return &HTTPModule{
		Routes:  tasksHandler.Routes(),
		Service: tasksServ,
	}, nil
}
