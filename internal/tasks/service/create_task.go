package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (s *TasksService) CreateTask(task domain.Task) (domain.Task, bool, error) {
	if err := s.validateTask(task); err != nil {
		return domain.Task{}, false, err
	}

	now := time.Now().Unix()
	task.CreatedAt = now
	task.UpdatedAt = now
	task.NextRunAt = now + task.IntervalSec
	if task.Enabled {
		task.StatusID = int64(statuses.StatusPending)
	} else {
		task.StatusID = int64(statuses.StatusDisabled)
	}

	created, inserted, err := s.tasksRepository.CreateTask(task)
	if err != nil {
		return domain.Task{}, false, fmt.Errorf("failed create task: %w", err)
	}

	if inserted && created.Enabled {
		s.heap.Upsert(&created)
	}
	return created, inserted, nil
}

func (s *TasksService) validateTask(task domain.Task) error {
	if strings.TrimSpace(task.Name) == "" {
		return fmt.Errorf("%w: name is required", apperr.ErrInvalidArgument)
	}
	if strings.TrimSpace(task.Type) == "" {
		return fmt.Errorf("%w: type is required", apperr.ErrInvalidArgument)
	}
	if task.IntervalSec < 0 {
		return fmt.Errorf("%w: interval_sec must be >= 0", apperr.ErrInvalidArgument)
	}
	if err := s.handlers.ValidateConfig(task.Type, task.Config); err != nil {
		return fmt.Errorf("%w: %s", apperr.ErrInvalidArgument, err.Error())
	}
	return nil
}
