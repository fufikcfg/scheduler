package http

import (
	"net/http"

	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type TasksHandler struct {
	taskService TasksService
}

type TasksService interface {
	Health() string
}

func NewTasksHandler(taskService TasksService) *TasksHandler {
	return &TasksHandler{
		taskService: taskService,
	}
}

func (h *TasksHandler) Routes() []server.Route {
	return []server.Route{
		{
			Version: "v1",
			Method:  http.MethodGet,
			Path:    "/tasks/health",
			Module:  h.Health,
		},
	}
}
