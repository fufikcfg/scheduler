package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/fufikcfg/scheduler/internal/statuses"
)

func (r *TasksRepository) UnlockStaleTasks(ctx context.Context, olderThanUnix int64) (int64, error) {
	now := time.Now().Unix()
	query := `
		UPDATE tasks
		SET locked_by = NULL,
		    locked_at = NULL,
		    status_id = ?,
		    updated_at = ?
		WHERE locked_at IS NOT NULL
		  AND locked_at <= ?
		  AND status_id = ?
	`

	result, err := r.sqlite.ExecContext(
		ctx,
		query,
		int64(statuses.StatusPending),
		now,
		olderThanUnix,
		int64(statuses.StatusRunning),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to unlock stale tasks: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}
