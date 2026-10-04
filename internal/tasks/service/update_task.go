package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type TaskUpdate struct {
	Name        *string
	Type        *string
	Config      *string
	IntervalSec *int64
	Enabled     *bool
}

func (s *TasksService) UpdateTaskFields(ctx context.Context, taskID int64, update TaskUpdate) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}

	if update.Name != nil {
		task.Name = *update.Name
	}
	if update.Type != nil {
		task.Type = *update.Type
	}
	if update.Config != nil {
		task.Config = update.Config
	}
	if update.IntervalSec != nil {
		task.IntervalSec = *update.IntervalSec
	}
	if update.Enabled != nil {
		task.Enabled = *update.Enabled
	}

	if err := s.validateTask(task); err != nil {
		return domain.Task{}, err
	}

	now := time.Now().Unix()
	fields := map[string]any{
		"name":         task.Name,
		"type":         task.Type,
		"config":       task.Config,
		"interval_sec": task.IntervalSec,
		"enabled":      task.Enabled,
		"updated_at":   now,
	}
	if update.IntervalSec != nil {
		fields["next_run_at"] = now + task.IntervalSec
	}
	if update.Enabled != nil {
		if *update.Enabled {
			fields["status_id"] = int64(statuses.StatusPending)
		} else {
			fields["status_id"] = int64(statuses.StatusDisabled)
			s.heap.Remove(taskID)
			s.heap.ClearInFlight(taskID)
		}
	}

	if err := s.tasksRepository.UpdateTask(ctx, taskID, fields); err != nil {
		return domain.Task{}, fmt.Errorf("failed to update task: %w", err)
	}

	updated, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}

	if updated.Enabled && !s.heap.IsInFlight(taskID) {
		s.heap.Upsert(&updated)
	}

	return updated, nil
}

func (s *TasksService) UpdateTask(ctx context.Context, taskID int64, fields map[string]any) error {
	if err := s.tasksRepository.UpdateTask(ctx, taskID, fields); err != nil {
		return err
	}
	return nil
}

func (s *TasksService) GetTask(ctx context.Context, taskID int64) (domain.Task, error) {
	if taskID <= 0 {
		return domain.Task{}, fmt.Errorf("%w: invalid task id", apperr.ErrInvalidArgument)
	}
	return s.tasksRepository.GetTask(ctx, taskID)
}

func (s *TasksService) DeleteTask(ctx context.Context, taskID int64) error {
	if err := s.tasksRepository.DeleteTask(ctx, taskID); err != nil {
		return err
	}
	s.heap.Remove(taskID)
	s.heap.ClearInFlight(taskID)
	return nil
}
