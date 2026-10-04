package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/go-chi/chi/v5"
)

type TaskDTOResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Enabled     bool    `json:"enabled"`
	Type        string  `json:"type"`
	Config      *string `json:"config"`
	Status      string  `json:"status"`
	IntervalSec int64   `json:"interval_sec"`
	NextRunAt   int64   `json:"next_run_at"`
	LastRunAt   *int64  `json:"last_run_at,omitempty"`
	LastError   *string `json:"last_error,omitempty"`
	LockedBy    *string `json:"locked_by,omitempty"`
	LockedAt    *int64  `json:"locked_at,omitempty"`
	UpdatedAt   int64   `json:"updated_at"`
	CreatedAt   int64   `json:"created_at"`
}

func TaskDTOFromDomain(task domain.Task) TaskDTOResponse {
	return TaskDTOResponse{
		ID:          strconv.FormatInt(task.ID, 10),
		Name:        task.Name,
		Enabled:     task.Enabled,
		Type:        task.Type,
		Config:      task.Config,
		Status:      statuses.StatusID(task.StatusID).String(),
		IntervalSec: task.IntervalSec,
		NextRunAt:   task.NextRunAt,
		LastRunAt:   task.LastRunAt,
		LastError:   task.LastError,
		LockedBy:    task.LockedBy,
		LockedAt:    task.LockedAt,
		UpdatedAt:   task.UpdatedAt,
		CreatedAt:   task.CreatedAt,
	}
}

func configFromRaw(raw json.RawMessage) *string {
	if len(raw) == 0 {
		return nil
	}
	return new(string(raw))
}

func parseTaskID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: invalid task id", apperr.ErrInvalidArgument)
	}
	return id, nil
}
