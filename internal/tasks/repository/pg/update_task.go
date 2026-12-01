package pg

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (r *TasksRepository) execUpdate(ctx context.Context, query string, args ...any) error {
	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	result, err := r.pool.Exec(opCtx, query, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("%w: task name already exists", apperr.ErrConflict)
		}
		return err
	}
	if result.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}
	return nil
}

func (r *TasksRepository) MarkStarted(ctx context.Context, taskID int64, owner string, now int64) error {
	query := `
		UPDATE tasks SET
		    status_id  = $2,
		    locked_by  = $3,
		    locked_at  = $4,
		    updated_at = $4
		WHERE id = $1
	`
	return r.execUpdate(ctx, query, taskID, int64(statuses.StatusRunning), owner, now)
}

func (r *TasksRepository) MarkUnsupported(ctx context.Context, taskID int64, errMsg string, now int64) error {
	query := `
		UPDATE tasks SET
		    enabled    = FALSE,
		    status_id  = $2,
		    last_error = $3,
		    locked_by  = NULL,
		    locked_at  = NULL,
		    updated_at = $4
		WHERE id = $1
	`
	return r.execUpdate(ctx, query, taskID, int64(statuses.StatusDisabled), errMsg, now)
}

func (r *TasksRepository) SetEnabled(ctx context.Context, taskID int64, enabled bool, now int64) error {
	query := `
		UPDATE tasks SET
		    enabled    = $2,
		    status_id  = CASE WHEN $2 THEN $3 ELSE $4 END,
		    locked_by  = CASE WHEN $2 THEN locked_by ELSE NULL END,
		    locked_at  = CASE WHEN $2 THEN locked_at ELSE NULL END,
		    updated_at = $5
		WHERE id = $1
	`
	return r.execUpdate(
		ctx,
		query,
		taskID,
		enabled,
		int64(statuses.StatusPending),
		int64(statuses.StatusDisabled),
		now,
	)
}

func (r *TasksRepository) Reschedule(ctx context.Context, taskID int64, nextRunAt, now int64) error {
	query := `
		UPDATE tasks SET
		    next_run_at = $2,
		    status_id   = $3,
		    updated_at  = $4
		WHERE id = $1
	`
	return r.execUpdate(ctx, query, taskID, nextRunAt, int64(statuses.StatusPending), now)
}

func (r *TasksRepository) UpdateDefinition(ctx context.Context, taskID int64, update domain.TaskUpdate) error {
	query := `
		UPDATE tasks SET
		    name         = $2,
		    type         = $3,
		    config       = $4,
		    interval_sec = $5,
		    enabled      = $6,
		    status_id    = $7,
		    next_run_at  = COALESCE($8, next_run_at),
		    updated_at   = $9
		WHERE id = $1
	`
	return r.execUpdate(
		ctx,
		query,
		taskID,
		update.Name,
		update.Type,
		update.Config,
		update.IntervalSec,
		update.Enabled,
		update.StatusID,
		update.NextRunAt,
		update.UpdatedAt,
	)
}

func (r *TasksRepository) UnlockTask(ctx context.Context, taskID int64, now int64) error {
	query := `
		UPDATE tasks SET
		    status_id  = $2,
		    locked_by  = NULL,
		    locked_at  = NULL,
		    updated_at = $3
		WHERE id = $1
	`
	return r.execUpdate(ctx, query, taskID, int64(statuses.StatusPending), now)
}

func (r *TasksRepository) MarkPending(ctx context.Context, taskID int64, now int64) error {
	query := `
		UPDATE tasks SET
		    status_id  = $2,
		    updated_at = $3
		WHERE id = $1
	`
	return r.execUpdate(ctx, query, taskID, int64(statuses.StatusPending), now)
}
