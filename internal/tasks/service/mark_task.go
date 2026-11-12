package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/statuses"
)

func (s *TasksService) MarkAsStarted(ctx context.Context, taskID int64, instance string) error {
	now := time.Now().Unix()

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"status_id":  statuses.StatusRunning,
		"locked_by":  instance,
		"locked_at":  now,
		"updated_at": now,
	})

	if err != nil {
		return fmt.Errorf("failed to mark task %d as started: %w", taskID, err)
	}

	return nil
}

func (s *TasksService) MarkAsFinished(ctx context.Context, taskID int64) error {
	now := time.Now().Unix()

	err := s.tasksRepository.CompleteTask(ctx, taskID, statuses.StatusSuccess, nil, now)
	if err != nil {
		return fmt.Errorf("failed to mark task %d as finished: %w", taskID, err)
	}

	return nil
}

func (s *TasksService) MarkAsFailed(ctx context.Context, taskID int64, errMsg string) error {
	now := time.Now().Unix()

	err := s.tasksRepository.CompleteTask(ctx, taskID, statuses.StatusFailed, &errMsg, now)
	if err != nil {
		return fmt.Errorf("failed to mark task %d as failed: %w", taskID, err)
	}

	return nil
}

func (s *TasksService) MarkAsInterrupted(ctx context.Context, taskID int64) error {
	now := time.Now().Unix()

	if err := s.tasksRepository.ReleaseClaimToPending(ctx, taskID, now); err != nil {
		return fmt.Errorf("failed to mark task %d as interrupted: %w", taskID, err)
	}

	s.heap.ClearInFlight(taskID)
	return nil
}

// MarkAsUnsupported выключает задачу, для типа которой нет исполнителя:
// повторять такой запуск бессмысленно.
func (s *TasksService) MarkAsUnsupported(ctx context.Context, taskID int64, errMsg string) error {
	now := time.Now().Unix()

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"enabled":    false,
		"status_id":  statuses.StatusDisabled,
		"last_error": errMsg,
		"locked_by":  nil,
		"locked_at":  nil,
		"updated_at": now,
	})
	if err != nil {
		return fmt.Errorf("failed to disable task %d with unknown type: %w", taskID, err)
	}

	s.heap.Remove(taskID)
	s.heap.ClearInFlight(taskID)
	return nil
}

func (s *TasksService) MarkAsDisabled(ctx context.Context, taskID int64) error {
	now := time.Now().Unix()

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"status_id":  statuses.StatusDisabled,
		"enabled":    false,
		"locked_by":  nil,
		"locked_at":  nil,
		"updated_at": now,
	})

	if err != nil {
		return fmt.Errorf("failed to mark task %d as disabled: %w", taskID, err)
	}

	s.heap.Remove(taskID)
	s.heap.ClearInFlight(taskID)
	return nil
}

func (s *TasksService) MarkAsEnabled(ctx context.Context, taskID int64) error {
	now := time.Now().Unix()

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"status_id":  statuses.StatusPending,
		"enabled":    true,
		"updated_at": now,
	})

	if err != nil {
		return fmt.Errorf("failed to mark task %d as enabled: %w", taskID, err)
	}

	task, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if !s.heap.IsInFlight(taskID) {
		s.heap.Upsert(&task)
	}
	return nil
}

func (s *TasksService) Unlock(ctx context.Context, taskID int64) error {
	now := time.Now().Unix()

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"status_id":  statuses.StatusPending,
		"locked_by":  nil,
		"locked_at":  nil,
		"updated_at": now,
	})

	if err != nil {
		return fmt.Errorf("failed to unlock task %d: %w", taskID, err)
	}

	s.heap.ClearInFlight(taskID)
	return nil
}

func (s *TasksService) UnlockStale(ctx context.Context, olderThanUnix int64) (int64, error) {
	affected, err := s.tasksRepository.UnlockStaleTasks(ctx, olderThanUnix)
	if err != nil {
		return 0, err
	}
	s.heap.ExpireInFlight(olderThanUnix)
	return affected, nil
}

func (s *TasksService) MarkAsPending(ctx context.Context, taskID int64) error {
	now := time.Now().Unix()

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"status_id":  statuses.StatusPending,
		"updated_at": now,
	})

	if err != nil {
		return fmt.Errorf("failed to mark task %d as pending: %w", taskID, err)
	}

	return nil
}
