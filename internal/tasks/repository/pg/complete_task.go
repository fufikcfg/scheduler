package pg

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
)

func (r *TasksRepository) CompleteTask(
	ctx context.Context,
	taskID int64,
	lastStatus statuses.StatusID,
	errMsg *string,
	now int64,
) error {
	query := `
		UPDATE tasks
		SET status_id   = CASE WHEN enabled AND interval_sec > 0 THEN $2::integer ELSE $3::integer END,
		    enabled     = enabled AND interval_sec > 0,
		    last_status_id = $4,
		    last_run_at = $5,
		    last_error  = $6,
		    locked_by   = NULL,
		    locked_at   = NULL,
		    next_run_at = CASE WHEN enabled AND interval_sec > 0 THEN $5 + interval_sec ELSE next_run_at END,
		    updated_at  = $5
		WHERE id = $1
	`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	result, err := r.pool.Exec(
		opCtx,
		query,
		taskID,
		// ::integer в ветках CASE обязателен: pgx не шлёт OID параметров,
		// сервер выводит тип из контекста, а у CASE его нет — без явного
		// каста CASE сводится к text и присваивание в integer падает.
		statuses.StatusPending,
		statuses.StatusDisabled,
		int64(lastStatus),
		now,
		errMsg,
	)
	if err != nil {
		return fmt.Errorf("failed to complete task: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("complete task %d: %w", taskID, apperr.ErrNotFound)
	}
	return nil
}

func (r *TasksRepository) ReleaseClaimToPending(ctx context.Context, taskID int64, now int64) error {
	query := `
		UPDATE tasks
		SET status_id   = $2,
		    next_run_at = $3,
		    locked_by   = NULL,
		    locked_at   = NULL,
		    updated_at  = $3
		WHERE id = $1
		  AND status_id = $4
	`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	_, err := r.pool.Exec(
		opCtx,
		query,
		taskID,
		statuses.StatusPending,
		now,
		statuses.StatusRunning,
	)
	if err != nil {
		return fmt.Errorf("failed to release interrupted task: %w", err)
	}
	return nil
}
