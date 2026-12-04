package taskshttp

import (
	"net/http"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/transport"
	"github.com/fufikcfg/scheduler/internal/transport/http/request"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

func (h *TasksHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	var req transport.CreateTaskRequest
	if err := request.Validate(w, r, &req); err != nil {
		responseHandler.Error(err, "failed validate create task")
		return
	}

	if err := h.validateTaskType(req.Type); err != nil {
		responseHandler.Error(err, "failed validate create task")
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	task, created, err := h.taskService.CreateTask(ctx, domain.NewTaskUninitialized(
		req.Name,
		req.Type,
		configFromRaw(req.Config),
		req.IntervalSec,
		enabled,
	))
	if err != nil {
		responseHandler.Error(err, "failed create task")
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	w.Header().Set("Location", taskLocation(task.ID))
	responseHandler.Success(status, TaskDTOFromDomain(task))
}
