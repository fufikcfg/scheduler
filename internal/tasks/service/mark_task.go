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
	nextRunAt := now
	if intervalSec > 0 {
		nextRunAt = now + intervalSec
	}

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"status_id":   statuses.StatusSuccess,
		"last_run_at": now,
		"next_run_at": nextRunAt,
		"last_error":  nil,
		"locked_by":   nil,
		"locked_at":   nil,
		"updated_at":  now,
	})

	if err != nil {
		return fmt.Errorf("failed to mark task %d as finished: %w", taskID, err)
	}

	return nil
}

func (s *TasksService) MarkAsFailed(ctx context.Context, taskID int64, errMsg string) error {
	now := time.Now().Unix()

	err := s.tasksRepository.UpdateTask(ctx, taskID, map[string]any{
		"status_id":   statuses.StatusFailed,
		"last_run_at": now,
		"last_error":  errMsg,
		"locked_by":   nil,
		"locked_at":   nil,
		"updated_at":  now,
	})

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
		"updated_at": now,
	})

	if err != nil {
		return fmt.Errorf("failed to mark task %d as disabled: %w", taskID, err)
	}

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

	return nil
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
