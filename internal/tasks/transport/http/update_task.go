package http

import (
	"encoding/json"
	"net/http"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/transport/http/request"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

type UpdateTaskRequest struct {
	Name        *string         `json:"name" validate:"omitempty,min=3,max=255"`
	Type        *string         `json:"type" validate:"omitempty"`
	Config      json.RawMessage `json:"config"`
	IntervalSec *int64          `json:"intervalSec" validate:"omitempty,gte=0"`
	Enabled     *bool           `json:"enabled"`
}

func (h *TasksHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	taskID, err := parseTaskID(r)
	if err != nil {
		responseHandler.Error(err, "failed validate task id")
		return
	}

	var req UpdateTaskRequest
	if err := request.Validate(w, r, &req); err != nil {
		responseHandler.Error(err, "failed validate update task")
		return
	}

	if req.Type != nil && *req.Type == "" {
		responseHandler.Error(
			apperr.NewValidationError(apperr.FieldError{
				Name:    "type",
				Message: "type is required",
			}),
			"failed validate update task",
		)
		return
	}

	update := service.TaskUpdate{
		Name:        req.Name,
		Type:        req.Type,
		IntervalSec: req.IntervalSec,
		Enabled:     req.Enabled,
	}
	if len(req.Config) > 0 {
		update.Config = configFromRaw(req.Config)
	}

	task, err := h.taskService.UpdateTaskFields(ctx, taskID, update)
	if err != nil {
		responseHandler.Error(err, "failed update task")
		return
	}

	responseHandler.Success(http.StatusOK, TaskDTOFromDomain(task))
}
