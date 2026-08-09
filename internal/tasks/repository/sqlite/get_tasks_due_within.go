package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (r *TasksRepository) GetTasksDueWithin(ctx context.Context, seconds int) ([]domain.Task, error) {
	deadline := time.Now().Unix() + int64(seconds)
	query := `
		SELECT
			id,
			name,
			type,
			payload,
			interval_sec,
			next_run_at,
			created_at,
			updated_at
		FROM tasks
		WHERE next_run_at IS NOT NULL
		  AND next_run_at <= ?
		ORDER BY next_run_at ASC;
	`

	rows, err := r.sqlite.Query(query, deadline)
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
		var task domain.Task

		err := rows.Scan(
			&task.ID,
			&task.Name,
			&task.Type,
			&task.Payload,
			&task.IntervalSec,
			&task.NextRunAt,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate due tasks: %w", err)
	}

	return tasks, nil
}
