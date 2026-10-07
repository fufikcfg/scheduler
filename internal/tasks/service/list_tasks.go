package service

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/pg"
)

func (s *TasksService) ListTasks(ctx context.Context, filter repository.ListFilter) ([]domain.Task, error) {
	return s.tasksRepository.ListTasks(ctx, filter)
}
