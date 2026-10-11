package http

import (
	"context"
	"net/http"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/pg"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type TasksHandler struct {
	taskService TasksService
	apiConfig   server.APIConfig
}

type TasksService interface {
	CreateTask(task domain.Task) (domain.Task, bool, error)
	GetTask(ctx context.Context, taskID int64) (domain.Task, error)
	ListTasks(ctx context.Context, filter repository.ListFilter) (repository.ListResult, error)
	UpdateTaskFields(ctx context.Context, taskID int64, update service.TaskUpdate) (domain.Task, error)
	DeleteTask(ctx context.Context, taskID int64) error
	MarkAsEnabled(ctx context.Context, taskID int64) error
	MarkAsDisabled(ctx context.Context, taskID int64) error
	RunTaskNow(ctx context.Context, taskID int64) (domain.Task, error)
}

func NewTasksHandler(taskService TasksService, apiConfig server.APIConfig) *TasksHandler {
	return &TasksHandler{
		taskService: taskService,
		apiConfig:   apiConfig,
	}
}

func (h *TasksHandler) Routes() []server.Route {
	return []server.Route{
		{Version: "v1", Method: http.MethodPost, Path: "/tasks", Module: h.CreateTask},
		{Version: "v1", Method: http.MethodGet, Path: "/tasks", Module: h.ListTasks},
		{Version: "v1", Method: http.MethodGet, Path: "/tasks/{id}", Module: h.GetTask},
		{Version: "v1", Method: http.MethodPut, Path: "/tasks/{id}", Module: h.UpdateTask},
		{Version: "v1", Method: http.MethodDelete, Path: "/tasks/{id}", Module: h.DeleteTask},
		{Version: "v1", Method: http.MethodPost, Path: "/tasks/{id}/enable", Module: h.EnableTask},
		{Version: "v1", Method: http.MethodPost, Path: "/tasks/{id}/disable", Module: h.DisableTask},
		{Version: "v1", Method: http.MethodPost, Path: "/tasks/{id}/run", Module: h.RunTask},
	}
}
