package pg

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
		    status_id = $1,
		    updated_at = $2
		WHERE locked_at IS NOT NULL
		  AND locked_at <= $3
		  AND status_id = $4
	`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	result, err := r.pool.Exec(
		opCtx,
		query,
		int64(statuses.StatusPending),
		now,
		olderThanUnix,
		int64(statuses.StatusRunning),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to unlock stale tasks: %w", err)
	}

	return result.RowsAffected(), nil
}
