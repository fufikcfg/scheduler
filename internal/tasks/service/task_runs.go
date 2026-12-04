package service

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

const runOutputLimit = 64 << 10

func (s *TasksService) RecordTaskRun(ctx context.Context, run domain.TaskRun) error {
	if run.OutputHead != nil && len(*run.OutputHead) > runOutputLimit {
		truncated := (*run.OutputHead)[:runOutputLimit] + "...(truncated)"
		run.OutputHead = &truncated
	}
	if err := s.tasksRepository.InsertTaskRun(ctx, run); err != nil {
		return fmt.Errorf("failed to record task run: %w", err)
	}
	return nil
}

func (s *TasksService) ListTaskRuns(
	ctx context.Context,
	taskID int64,
	limit, offset int,
) (domain.TaskRunListResult, error) {
	if taskID <= 0 {
		return domain.TaskRunListResult{}, fmt.Errorf("%w: invalid task id", apperr.ErrInvalidArgument)
	}
	if _, err := s.tasksRepository.GetTask(ctx, taskID); err != nil {
		return domain.TaskRunListResult{}, err
	}
	return s.tasksRepository.ListTaskRuns(ctx, domain.TaskRunListFilter{
		TaskID: taskID,
		Limit:  limit,
		Offset: offset,
	})
}
