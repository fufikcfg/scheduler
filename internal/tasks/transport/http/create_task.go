package http

import (
	"net/http"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/request"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

type CreateTaskRequest struct {
	Name        string  `json:"name" validate:"required,min=3,max=255"`
	Type        string  `json:"type" validate:"required,min=3,max=100"`
	Payload     *string `json:"payload,omitempty" validate:"omitempty,json"`
	IntervalSec int64   `json:"interval_sec,omitempty" validate:"omitempty"`
}

type CreateTaskResponse TaskDTOResponse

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

	taskDomain := domainFromDTO(req)
	task, err := h.taskService.CreateTask(taskDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed create task")
		return
	}

	responseHandler.Response(http.StatusCreated, task)
}
