package service

import (
	"context"

	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/pg"
)

func (s *TasksService) ListTasks(ctx context.Context, filter repository.ListFilter) (repository.ListResult, error) {
	return s.tasksRepository.ListTasks(ctx, filter)
}
