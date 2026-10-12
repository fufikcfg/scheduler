package http

import (
	"encoding/json"
	"net/http"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/transport/http/request"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

type CreateTaskRequest struct {
	Name        string          `json:"name" validate:"required,min=3,max=255"`
	Type        string          `json:"type" validate:"required"`
	Config      json.RawMessage `json:"config"`
	IntervalSec int64           `json:"intervalSec" validate:"gte=0"`
	Enabled     *bool           `json:"enabled"`
}

func (h *TasksHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	var req CreateTaskRequest
	if err := request.Validate(w, r, &req); err != nil {
		responseHandler.Error(err, "failed validate create task")
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	task, created, err := h.taskService.CreateTask(domain.NewTaskUninitialized(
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
	responseHandler.Success(status, TaskDTOFromDomain(task))
}
