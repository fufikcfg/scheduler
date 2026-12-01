package transport

import (
	"encoding/json"
	"strconv"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

type CreateTaskRequest struct {
	Name        string          `json:"name" validate:"required,min=3,max=255"`
	Type        string          `json:"type" validate:"required"`
	Config      json.RawMessage `json:"config"`
	IntervalSec int64           `json:"intervalSec" validate:"gte=0"`
	Enabled     *bool           `json:"enabled"`
}

type UpdateTaskRequest struct {
	Name        *string         `json:"name,omitempty" validate:"omitempty,min=3,max=255"`
	Type        *string         `json:"type,omitempty" validate:"omitempty"`
	Config      json.RawMessage `json:"config,omitempty"`
	IntervalSec *int64          `json:"intervalSec,omitempty" validate:"omitempty,gte=0"`
	Enabled     *bool           `json:"enabled,omitempty"`
}

func ParseTaskID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, apperr.NewValidationError(apperr.FieldError{
			Name:    "id",
			Message: "invalid task id",
		})
	}
	return id, nil
}
