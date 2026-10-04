package tasks

import (
	"github.com/fufikcfg/scheduler/internal/minheap"
	lite "github.com/fufikcfg/scheduler/internal/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks/handler"
	"github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/tasks/transport/http"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type HTTPModule struct {
	Routes  []server.Route
	Service *service.TasksService
}

func NewHTTPModule(
	lite *lite.ConnectionSQLite,
	heap *minheap.TaskHeap,
	handlers *handler.Registry,
) (*HTTPModule, error) {
	tasksRepo := sqlite.NewTasksRepository(lite)
	tasksServ := service.NewTasksService(tasksRepo, heap, handlers)
	tasksHandler := http.NewTasksHandler(tasksServ)
	return &HTTPModule{
		Routes:  tasksHandler.Routes(),
		Service: tasksServ,
	}, nil
}
