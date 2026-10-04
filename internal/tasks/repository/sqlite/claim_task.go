package sqlite

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/statuses"
)

func (r *TasksRepository) ClaimTask(ctx context.Context, taskID int64, lockedBy string, now int64) (bool, error) {
	query := `
		UPDATE tasks
		SET locked_by = ?,
		    locked_at = ?,
		    status_id = ?,
		    updated_at = ?
		WHERE id = ?
		  AND enabled = 1
		  AND locked_by IS NULL
		  AND status_id IN (?, ?, ?)
	`

	result, err := r.sqlite.ExecContext(
		ctx,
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

	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

func (r *TasksRepository) ReleaseClaim(ctx context.Context, taskID int64, lockedBy string, now int64) error {
	query := `
		UPDATE tasks
		SET locked_by = NULL,
		    locked_at = NULL,
		    status_id = ?,
		    updated_at = ?
		WHERE id = ?
		  AND locked_by = ?
		  AND status_id = ?
	`

	_, err := r.sqlite.ExecContext(
		ctx,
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
