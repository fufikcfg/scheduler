package service

import (
	"context"
	"time"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (s *TasksService) GetTasksDueWithin(ctx context.Context, within time.Duration) ([]domain.Task, error) {
	return s.tasksRepository.GetTasksDueWithin(ctx, within)
}
