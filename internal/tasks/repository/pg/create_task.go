package pg

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/jackc/pgx/v5"
)

func (r *TasksRepository) CreateTask(ctx context.Context, task domain.Task) (domain.Task, bool, error) {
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

	query := `
		INSERT INTO tasks (
		    name, enabled, type, config, status_id,
		    anchor_at, interval_sec, next_run_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (name) DO NOTHING
		RETURNING` + taskColumns

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	row := r.pool.QueryRow(
		opCtx,
		query,
		task.Name,
		task.Enabled,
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
		if errors.Is(err, pgx.ErrNoRows) {
			existing, getErr := r.GetTaskByName(ctx, task.Name)
			if getErr != nil {
				return domain.Task{}, false, getErr
			}
			return existing, false, nil
		}
		return domain.Task{}, false, fmt.Errorf("failed create task: %w", err)
	}

	return created, true, nil
}
