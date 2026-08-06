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
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING 
			id, name, type, payload, 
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

	var created domain.Task
	err := row.Scan(
		&created.ID,
		&created.Name,
		&created.Type,
		&created.Payload,
		&created.IntervalSec,
		&created.NextRunAt,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return domain.Task{}, fmt.Errorf("failed create task: %w", err)
	}

	return created, nil
}
