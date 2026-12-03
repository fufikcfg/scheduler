package taskshttp

import (
	"context"
	"net/http"
	"slices"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
)

type TasksHandler struct {
	taskService  TasksService
	apiConfig    server.APIConfig
	allowedTypes []string
}

type TasksService interface {
	CreateTask(ctx context.Context, task domain.Task) (domain.Task, bool, error)
	GetTask(ctx context.Context, taskID int64) (domain.Task, error)
	ListTasks(ctx context.Context, filter domain.ListFilter) (domain.ListResult, error)
	UpdateTaskFields(ctx context.Context, taskID int64, update service.TaskUpdate) (domain.Task, error)
	DeleteTask(ctx context.Context, taskID int64) error
	MarkEnabled(ctx context.Context, taskID int64) error
	MarkDisabled(ctx context.Context, taskID int64) error
	RunTaskNow(ctx context.Context, taskID int64) (domain.Task, error)
	ListTaskRuns(ctx context.Context, taskID int64, limit, offset int) (domain.TaskRunListResult, error)
}

// NewTasksHandler: allowedTypes — зарегистрированные типы исполнителей
// (собираются в wire при регистрации), нужны для валидации поля type
// на уровне запроса, до похода в service.
func NewTasksHandler(
	taskService TasksService,
	apiConfig server.APIConfig,
	allowedTypes []string,
) *TasksHandler {
	types := slices.Clone(allowedTypes)
	slices.Sort(types)
	return &TasksHandler{
		taskService:  taskService,
		apiConfig:    apiConfig,
		allowedTypes: types,
	}
}

func (h *TasksHandler) Routes() []server.Route {
	return []server.Route{
		{Version: "v1", Method: http.MethodPost, Path: "/tasks", Module: h.CreateTask},
		{Version: "v1", Method: http.MethodGet, Path: "/tasks", Module: h.ListTasks},
		{Version: "v1", Method: http.MethodGet, Path: "/tasks/{id}", Module: h.GetTask},
		{Version: "v1", Method: http.MethodPatch, Path: "/tasks/{id}", Module: h.UpdateTask},
		{Version: "v1", Method: http.MethodDelete, Path: "/tasks/{id}", Module: h.DeleteTask},
		{Version: "v1", Method: http.MethodPost, Path: "/tasks/{id}/enable", Module: h.EnableTask},
		{Version: "v1", Method: http.MethodPost, Path: "/tasks/{id}/disable", Module: h.DisableTask},
		{Version: "v1", Method: http.MethodPost, Path: "/tasks/{id}/run", Module: h.RunTask},
		{Version: "v1", Method: http.MethodGet, Path: "/tasks/{id}/runs", Module: h.ListTaskRuns},
	}
}
