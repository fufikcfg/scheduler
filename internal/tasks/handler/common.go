package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

// TODO: Отрефакторить, вместо Success bool использовать Statuses + поменять имя структуры на мб Run или TaskExecution

type TaskResult struct {
	Success bool
	Error   error
	Data    map[string]any
}

type TaskHandler interface {
	ValidateConfig(config *string) error
	Before(ctx context.Context, task *domain.Task, data map[string]any) error
	Execute(ctx context.Context, task *domain.Task, data map[string]any) (*TaskResult, error)
	After(ctx context.Context, task *domain.Task, result *TaskResult, data map[string]any) error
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
