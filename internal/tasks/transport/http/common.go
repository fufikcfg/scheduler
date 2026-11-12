package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/go-chi/chi/v5"
)

type TaskDTOResponse struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Enabled     bool            `json:"enabled"`
	Type        string          `json:"type"`
	Config      json.RawMessage `json:"config"`
	Status      string          `json:"status"`
	LastStatus  *string         `json:"lastStatus"`
	IntervalSec int64           `json:"intervalSec"`
	NextRunAt   int64           `json:"nextRunAt"`
	LastRunAt   *int64          `json:"lastRunAt"`
	LastError   *string         `json:"lastError"`
	LockedBy    *string         `json:"lockedBy"`
	LockedAt    *int64          `json:"lockedAt"`
	UpdatedAt   int64           `json:"updatedAt"`
	CreatedAt   int64           `json:"createdAt"`
}

func TaskDTOFromDomain(task domain.Task) TaskDTOResponse {
	var config json.RawMessage
	if task.Config != nil {
		config = json.RawMessage(*task.Config)
	}

	var lastStatus *string
	if task.LastStatusID != nil {
		name := statuses.StatusID(*task.LastStatusID).String()
		lastStatus = &name
	}

	return TaskDTOResponse{
		ID:          strconv.FormatInt(task.ID, 10),
		Name:        task.Name,
		Enabled:     task.Enabled,
		Type:        task.Type,
		Config:      config,
		Status:      statuses.StatusID(task.StatusID).String(),
		LastStatus:  lastStatus,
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
		return 0, apperr.NewValidationError(apperr.FieldError{
			Name:    "id",
			Message: "invalid task id",
		})
	}
	return id, nil
}
