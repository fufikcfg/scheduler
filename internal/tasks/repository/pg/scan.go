package pg

import (
	"fmt"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

const taskColumns = `
	id,
	name,
	enabled,
	type,
	config,
	status_id,
	last_status_id,
	interval_sec,
	next_run_at,
	last_run_at,
	last_error,
	updated_at,
	created_at,
	locked_by,
	locked_at
`

type scanner interface {
	Scan(dest ...any) error
}

// taskScanDests — адреса полей в порядке taskColumns; общий список для обоих сканеров.
func taskScanDests(task *domain.Task) []any {
	return []any{
		&task.ID,
		&task.Name,
		&task.Enabled,
		&task.Type,
		&task.Config,
		&task.StatusID,
		&task.LastStatusID,
		&task.IntervalSec,
		&task.NextRunAt,
		&task.LastRunAt,
		&task.LastError,
		&task.UpdatedAt,
		&task.CreatedAt,
		&task.LockedBy,
		&task.LockedAt,
	}
}

func scanTask(s scanner) (domain.Task, error) {
	var task domain.Task
	if err := s.Scan(taskScanDests(&task)...); err != nil {
		return domain.Task{}, fmt.Errorf("failed to scan task: %w", err)
	}
	return task, nil
}

// scanTaskWithTotal — для ListTasks с COUNT(*) OVER () последней колонкой.
func scanTaskWithTotal(s scanner) (domain.Task, int64, error) {
	var task domain.Task
	var total int64
	if err := s.Scan(append(taskScanDests(&task), &total)...); err != nil {
		return domain.Task{}, 0, fmt.Errorf("failed to scan task: %w", err)
	}
	return task, total, nil
}
