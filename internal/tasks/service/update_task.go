package service

import (
	"context"
)

func (s *TasksService) UpdateTask(ctx context.Context, taskID int64, fields map[string]any) error {
	if err := s.tasksRepository.UpdateTask(ctx, taskID, fields); err != nil {
		return err
	}

	return nil
}
