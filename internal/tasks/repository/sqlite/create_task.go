package sqlite

import (
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (r *TasksRepository) CreateTask(task domain.Task) (domain.Task, error) {
	now := time.Now().Unix()
	if task.CreatedAt <= 0 {
		task.CreatedAt = now
	}
	if task.UpdatedAt <= 0 {
		task.UpdatedAt = now
	}
	if task.NextRunAt <= 0 {
		task.NextRunAt = now + task.IntervalSec
	}
	if task.StatusID == 0 {
		task.StatusID = int64(statuses.StatusPending)
	}

	enabled := 0
	if task.Enabled {
		enabled = 1
	}

	query := `
		INSERT INTO tasks (
		    name, enabled, type, config, status_id,
		    anchor_at, interval_sec, next_run_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING` + taskColumns

	row := r.sqlite.QueryRow(
		query,
		task.Name,
		enabled,
		task.Type,
		task.Config,
		task.StatusID,
		now,
		task.IntervalSec,
		task.NextRunAt,
		task.CreatedAt,
		task.UpdatedAt,
	)

	created, err := scanTask(row)
	if err != nil {
		return domain.Task{}, fmt.Errorf("failed create task: %w", err)
	}

	return created, nil
}
