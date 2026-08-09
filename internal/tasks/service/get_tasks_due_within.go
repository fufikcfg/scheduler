package service

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (s *TasksService) GetTasksDueWithin(ctx context.Context, seconds int) ([]domain.Task, error) {
	return s.tasksRepository.GetTasksDueWithin(ctx, seconds)
}
