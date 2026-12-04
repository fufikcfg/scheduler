package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (s *TasksService) RunTaskNow(ctx context.Context, taskID int64) (domain.Task, error) {
	if s.heap.IsInFlight(taskID) {
		return domain.Task{}, fmt.Errorf("%w: task is already running", apperr.ErrConflict)
	}

	task, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}
	if !task.Enabled {
		return domain.Task{}, fmt.Errorf("%w: task is disabled", apperr.ErrInvalidArgument)
	}

	now := time.Now().Unix()
	if err := s.tasksRepository.Reschedule(ctx, taskID, now, now); err != nil {
		return domain.Task{}, fmt.Errorf("failed to schedule task: %w", err)
	}

	updated, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}

	s.heap.Upsert(&updated)
	return updated, nil
}

func (s *TasksService) EnqueueAfterComplete(task domain.Task) {
	s.heap.ClearInFlight(task.ID)
	if !task.Enabled || task.IntervalSec <= 0 {
		s.heap.Remove(task.ID)
		return
	}
	s.heap.Upsert(&task)
}

func (s *TasksService) ReleaseInFlight(taskID int64) {
	s.heap.ClearInFlight(taskID)
}
