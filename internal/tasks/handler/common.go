package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type TaskExecution struct {
	Status statuses.StatusID
	Error  error
	Data   map[string]any
}

func NewSuccessExecution(data map[string]any) *TaskExecution {
	return &TaskExecution{
		Status: statuses.StatusSuccess,
		Data:   data,
	}
}

func NewFailedExecution(err error) *TaskExecution {
	return &TaskExecution{
		Status: statuses.StatusFailed,
		Error:  err,
	}
}

func (e *TaskExecution) OK() bool {
	return e != nil && e.Status == statuses.StatusSuccess
}

type TaskHandler interface {
	ValidateConfig(config *string) error
	Before(ctx context.Context, task *domain.Task, data map[string]any) error
	Execute(ctx context.Context, task *domain.Task, data map[string]any) (*TaskExecution, error)
	After(ctx context.Context, task *domain.Task, result *TaskExecution, data map[string]any) error
}

func decodeJSONConfig(config *string, dest any) error {
	if config == nil || strings.TrimSpace(*config) == "" {
		return fmt.Errorf("config is required")
	}

	dec := json.NewDecoder(strings.NewReader(*config))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		return fmt.Errorf("config is not valid JSON: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("config must be a single JSON value")
	}
	return nil
}
