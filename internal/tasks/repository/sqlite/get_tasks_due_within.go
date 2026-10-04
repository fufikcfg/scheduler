package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (r *TasksRepository) GetTasksDueWithin(ctx context.Context, seconds int) ([]domain.Task, error) {
	deadline := time.Now().Unix() + int64(seconds)
	query := `
		SELECT` + taskColumns + `
		FROM tasks
		WHERE enabled = 1
		  AND locked_by IS NULL
		  AND locked_at IS NULL
		  AND status_id IN (?, ?, ?)
		  AND next_run_at IS NOT NULL
		  AND next_run_at <= ?
		  AND (interval_sec > 0 OR status_id = ?)
		ORDER BY next_run_at ASC;
	`

	rows, err := r.sqlite.QueryContext(
		ctx,
		query,
		int64(statuses.StatusPending),
		int64(statuses.StatusSuccess),
		int64(statuses.StatusFailed),
		deadline,
		int64(statuses.StatusPending),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query due tasks: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			logger.FromContext(ctx).Warn("failed to close sqlite rows")
		}
	}()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate due tasks: %w", err)
	}

	return tasks, nil
}
