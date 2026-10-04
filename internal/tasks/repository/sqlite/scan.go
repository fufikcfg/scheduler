package sqlite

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

func scanTask(s scanner) (domain.Task, error) {
	var task domain.Task
	var enabled int64
	if err := s.Scan(
		&task.ID,
		&task.Name,
		&enabled,
		&task.Type,
		&task.Config,
		&task.StatusID,
		&task.IntervalSec,
		&task.NextRunAt,
		&task.LastRunAt,
		&task.LastError,
		&task.UpdatedAt,
		&task.CreatedAt,
		&task.LockedBy,
		&task.LockedAt,
	); err != nil {
		return domain.Task{}, fmt.Errorf("failed to scan task: %w", err)
	}
	task.Enabled = enabled != 0
	return task, nil
}
