package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/utils/apputil"
)

func (s *TasksService) ClaimTask(ctx context.Context, taskID int64) (domain.Task, bool, error) {
	now := time.Now().Unix()
	claimed, err := s.tasksRepository.ClaimTask(ctx, taskID, instanceName(), now)
	if err != nil {
		return domain.Task{}, false, err
	}
	if !claimed {
		return domain.Task{}, false, nil
	}

	task, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		if releaseErr := s.ReleaseClaim(ctx, taskID); releaseErr != nil {
			return domain.Task{}, false, fmt.Errorf("failed to read claimed task: %w (release: %v)", err, releaseErr)
		}
		return domain.Task{}, false, fmt.Errorf("failed to read claimed task: %w", err)
	}
	return task, true, nil
}

func (s *TasksService) ReleaseClaim(ctx context.Context, taskID int64) error {
	if err := s.tasksRepository.ReleaseClaim(ctx, taskID, instanceName(), time.Now().Unix()); err != nil {
		return err
	}
	s.heap.ClearInFlight(taskID)
	return nil
}

func instanceName() string {
	name, err := (apputil.InstanceAppName{}).GetInstanceAppName()
	if err != nil || strings.TrimSpace(name) == "" {
		return "scheduler"
	}
	return name
}
