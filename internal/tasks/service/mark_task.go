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

func (s *TasksService) MarkAsFinished(ctx context.Context, taskID int64, intervalSec int64) error {
	now := time.Now().Unix()
	fields := map[string]any{
		"status_id":   statuses.StatusSuccess,
		"last_run_at": now,
		"last_error":  nil,
		"locked_by":   nil,
		"locked_at":   nil,
		"updated_at":  now,
	}

	if intervalSec > 0 {
		fields["next_run_at"] = now + intervalSec
	} else {
		fields["enabled"] = false
		fields["status_id"] = statuses.StatusSuccess
	}

	err := s.tasksRepository.UpdateTask(ctx, taskID, fields)
	if err != nil {
		return fmt.Errorf("failed to mark task %d as finished: %w", taskID, err)
	}

	return nil
}

func (s *TasksService) MarkAsFailed(ctx context.Context, taskID int64, errMsg string, intervalSec int64) error {
	now := time.Now().Unix()
	fields := map[string]any{
		"status_id":   statuses.StatusFailed,
		"last_run_at": now,
		"last_error":  errMsg,
		"locked_by":   nil,
		"locked_at":   nil,
		"updated_at":  now,
	}
	if intervalSec > 0 {
		fields["next_run_at"] = now + intervalSec
	}

	err := s.tasksRepository.UpdateTask(ctx, taskID, fields)
	if err != nil {
		return fmt.Errorf("failed to mark task %d as failed: %w", taskID, err)
	}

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
