package service

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (s *TasksService) ListTasks(ctx context.Context, filter domain.ListFilter) (domain.ListResult, error) {
	return s.tasksRepository.ListTasks(ctx, filter)
}
