package pg

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

func (r *TasksRepository) DeleteTask(ctx context.Context, taskID int64) error {
	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	result, err := r.pool.Exec(opCtx, `DELETE FROM tasks WHERE id = $1`, taskID)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	if result.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}

	return nil
}
