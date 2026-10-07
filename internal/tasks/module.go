package tasks

import (
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
	"github.com/fufikcfg/scheduler/internal/tasks/handler"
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
	heap *minheap.TaskHeap,
	handlers *handler.Registry,
	apiConfig server.APIConfig,
) (*HTTPModule, error) {
	tasksRepo := pg.NewTasksRepository(db)
	tasksServ := service.NewTasksService(tasksRepo, heap, handlers)
	tasksHandler := http.NewTasksHandler(tasksServ, apiConfig)
	return &HTTPModule{
		Routes:  tasksHandler.Routes(),
		Service: tasksServ,
	}, nil
}
