package handler

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type TaskResult struct {
	Success bool
	Error   error
	Data    map[string]any
}

type TaskHandler interface {
	Before(ctx context.Context, task *domain.Task, data map[string]any) error
	Execute(ctx context.Context, task *domain.Task, data map[string]any) (*TaskResult, error)
	After(ctx context.Context, task *domain.Task, result *TaskResult, data map[string]any) error
}
