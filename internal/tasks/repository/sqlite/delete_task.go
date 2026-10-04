package sqlite

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

func (r *TasksRepository) DeleteTask(ctx context.Context, taskID int64) error {
	result, err := r.sqlite.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, taskID)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return apperr.ErrNotFound
	}

	return nil
}
