package sqlite

import (
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (r *TasksRepository) CreateTask(task domain.Task) (domain.Task, error) {
	createdAt := time.Now().Unix()
	query := `
		INSERT INTO tasks (
			name, type, payload, status_id, 
			interval_sec, next_run_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING 
			id, name, enabled, type, payload, status_id, 
			interval_sec, next_run_at, created_at, updated_at;
	`

	row := r.sqlite.QueryRow(
		query,
		task.Name,
		task.Type,
		task.Payload,
		1,
		task.IntervalSec,
		task.IntervalSec,
		createdAt,
		createdAt,
	)

	err := row.Scan(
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
		return domain.Task{}, fmt.Errorf("failed create task: %w", err)
	}

	return task, nil
}
