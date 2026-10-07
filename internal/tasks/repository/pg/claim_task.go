package pg

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/statuses"
)

func (r *TasksRepository) ClaimTask(ctx context.Context, taskID int64, lockedBy string, now int64) (bool, error) {
	query := `
		UPDATE tasks
		SET locked_by = $1,
		    locked_at = $2,
		    status_id = $3,
		    updated_at = $4
		WHERE id = $5
		  AND enabled = TRUE
		  AND locked_by IS NULL
		  AND status_id IN ($6, $7, $8)
	`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	result, err := r.pool.Exec(
		opCtx,
		query,
		lockedBy,
		now,
		int64(statuses.StatusRunning),
		now,
		taskID,
		int64(statuses.StatusPending),
		int64(statuses.StatusSuccess),
		int64(statuses.StatusFailed),
	)
	if err != nil {
		return false, fmt.Errorf("failed to claim task: %w", err)
	}

	return result.RowsAffected() > 0, nil
}

func (r *TasksRepository) ReleaseClaim(ctx context.Context, taskID int64, lockedBy string, now int64) error {
	query := `
		UPDATE tasks
		SET locked_by = NULL,
		    locked_at = NULL,
		    status_id = $1,
		    updated_at = $2
		WHERE id = $3
		  AND locked_by = $4
		  AND status_id = $5
	`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	_, err := r.pool.Exec(
		opCtx,
		query,
		int64(statuses.StatusPending),
		now,
		taskID,
		lockedBy,
		int64(statuses.StatusRunning),
	)
	if err != nil {
		return fmt.Errorf("failed to release task claim: %w", err)
	}
	return nil
}
