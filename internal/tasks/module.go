package tasks

import (
	lite "github.com/fufikcfg/scheduler/internal/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/tasks/transport/http"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type HTTPModule struct {
	Routes  []server.Route
	Service *service.TasksService
}

func NewHTTPModule(lite *lite.ConnectionSQLite) (*HTTPModule, error) {
	tasksRepo := sqlite.NewTasksRepository(lite)
	tasksServ := service.NewTasksService(tasksRepo)
	tasksHandler := http.NewTasksHandler(tasksServ)
	return &HTTPModule{
		Routes:  tasksHandler.Routes(),
		Service: tasksServ,
	}, nil
}
