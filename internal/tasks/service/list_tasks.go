package service

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
)

func (s *TasksService) ListTasks(ctx context.Context, filter repository.ListFilter) ([]domain.Task, error) {
	return s.tasksRepository.ListTasks(ctx, filter)
}
