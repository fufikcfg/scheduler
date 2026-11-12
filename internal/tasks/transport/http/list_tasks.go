package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/statuses"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/pg"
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
			responseHandler.Error(
				apperr.NewValidationError(apperr.FieldError{
					Name:    "enabled",
					Message: "enabled must be a boolean",
				}),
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
			responseHandler.Error(
				apperr.NewValidationError(apperr.FieldError{
					Name:    "status",
					Message: "unknown status filter",
				}),
				"failed validate list tasks",
			)
			return
		}
		statusID := int64(status)
		if status == statuses.StatusSuccess || status == statuses.StatusFailed {
			filter.LastStatusID = &statusID
		} else {
			filter.StatusID = &statusID
		}
	}

	limit, offset, err := h.parsePagination(query.Get("limit"), query.Get("offset"))
	if err != nil {
		responseHandler.Error(err, "failed validate list tasks")
		return
	}
	filter.Limit = limit
	filter.Offset = offset

	result, err := h.taskService.ListTasks(ctx, filter)
	if err != nil {
		responseHandler.Error(err, "failed list tasks")
		return
	}

	items := make([]TaskDTOResponse, 0, len(result.Items))
	for _, task := range result.Items {
		items = append(items, TaskDTOFromDomain(task))
	}

	payload, err := response.SelectFields(items, query.Get("fields"))
	if err != nil {
		responseHandler.Error(err, "failed validate list tasks")
		return
	}

	responseHandler.SuccessList(http.StatusOK, payload, response.ListMeta{
		Limit:  limit,
		Offset: offset,
		Total:  result.Total,
	})
}

func (h *TasksHandler) parsePagination(limitRaw, offsetRaw string) (int, int, error) {
	limit := h.apiConfig.MaxLimit
	if limit <= 0 {
		limit = 100
	}
	if strings.TrimSpace(limitRaw) != "" {
		parsed, err := strconv.Atoi(limitRaw)
		if err != nil {
			return 0, 0, apperr.NewValidationError(apperr.FieldError{
				Name:    "limit",
				Message: "limit must be an integer",
			})
		}
		if parsed < 1 {
			return 0, 0, apperr.NewValidationError(apperr.FieldError{
				Name:    "limit",
				Message: "limit must be greater than or equal to 1",
			})
		}
		if h.apiConfig.MaxLimit > 0 && parsed > h.apiConfig.MaxLimit {
			return 0, 0, apperr.NewValidationError(apperr.FieldError{
				Name:    "limit",
				Message: "limit must be less than or equal to " + strconv.Itoa(h.apiConfig.MaxLimit),
			})
		}
		limit = parsed
	}

	offset := 0
	if strings.TrimSpace(offsetRaw) != "" {
		parsed, err := strconv.Atoi(offsetRaw)
		if err != nil {
			return 0, 0, apperr.NewValidationError(apperr.FieldError{
				Name:    "offset",
				Message: "offset must be an integer",
			})
		}
		offset = parsed
	}
	if offset < 0 {
		return 0, 0, apperr.NewValidationError(apperr.FieldError{
			Name:    "offset",
			Message: "offset must be greater than or equal to 0",
		})
	}

	return limit, offset, nil
}
