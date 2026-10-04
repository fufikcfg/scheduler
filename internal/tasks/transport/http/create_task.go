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
	IntervalSec int64           `json:"interval_sec" validate:"gte=0"`
}

func (h *TasksHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(
		logger.FromContext(ctx),
		w,
	)

	var req CreateTaskRequest
	if err := request.Validate(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed validate create task")
		return
	}

	task, err := h.taskService.CreateTask(domain.NewTaskUninitialized(
		req.Name,
		req.Type,
		configFromRaw(req.Config),
		req.IntervalSec,
	))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed create task")
		return
	}

	responseHandler.Response(http.StatusCreated, TaskDTOFromDomain(task))
}
