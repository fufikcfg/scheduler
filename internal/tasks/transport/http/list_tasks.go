package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/statuses"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

func (h *TasksHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	filter := repository.ListFilter{}
	query := r.URL.Query()

	if raw := strings.TrimSpace(query.Get("enabled")); raw != "" {
		enabled, err := strconv.ParseBool(raw)
		if err != nil {
			responseHandler.ErrorResponse(
				fmt.Errorf("%w: enabled must be a boolean", apperr.ErrInvalidArgument),
				"failed validate list tasks",
			)
			return
		}
		filter.Enabled = &enabled
	}

	if raw := strings.TrimSpace(query.Get("type")); raw != "" {
		filter.Type = &raw
	}

	if raw := strings.TrimSpace(query.Get("status")); raw != "" {
		status, err := statuses.ParseStatus(strings.ToUpper(raw))
		if err != nil {
			responseHandler.ErrorResponse(
				fmt.Errorf("%w: unknown status filter", apperr.ErrInvalidArgument),
				"failed validate list tasks",
			)
			return
		}
		statusID := int64(status)
		filter.StatusID = &statusID
	}

	tasks, err := h.taskService.ListTasks(ctx, filter)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed list tasks")
		return
	}

	items := make([]TaskDTOResponse, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, TaskDTOFromDomain(task))
	}

	responseHandler.Response(http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}
