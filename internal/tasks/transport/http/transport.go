package http

import (
	"net/http"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type TasksHandler struct {
	taskService TasksService
}

type TasksService interface {
	CreateTask(task domain.Task) (domain.Task, error)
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
			Method:  http.MethodPost,
			Path:    "/tasks",
			Module:  h.CreateTask,
		},
	}
}
