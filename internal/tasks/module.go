package tasks

import (
	"github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/tasks/transport/http"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type HTTPModule struct {
	HTTPHandler *http.TasksHandler
	Routes      []server.Route
}

func NewHTTPModule() (*HTTPModule, error) {
	tasksRepo := sqlite.NewTasksRepository()
	tasksServ := service.NewTasksService(tasksRepo)
	tasksHandler := http.NewTasksHandler(tasksServ)
	return &HTTPModule{
		HTTPHandler: tasksHandler,
		Routes:      tasksHandler.Routes(),
	}, nil
}
