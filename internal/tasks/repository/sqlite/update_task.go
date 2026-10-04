package sqlite

import (
	"context"
	"fmt"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

var allowedUpdateFields = map[string]struct{}{
	"name":         {},
	"enabled":      {},
	"type":         {},
	"config":       {},
	"status_id":    {},
	"interval_sec": {},
	"next_run_at":  {},
	"last_run_at":  {},
	"last_error":   {},
	"updated_at":   {},
	"locked_by":    {},
	"locked_at":    {},
}

func (r *TasksRepository) UpdateTask(ctx context.Context, taskID int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}

	args := make([]any, 0, len(fields)+1)
	setClauses := make([]string, 0, len(fields))

	for key, value := range fields {
		if _, ok := allowedUpdateFields[key]; !ok {
			return fmt.Errorf("%w: unknown field %q", apperr.ErrInvalidArgument, key)
		}
		setClauses = append(setClauses, key+" = ?")
		args = append(args, value)
	}

	query := "UPDATE tasks SET " + strings.Join(setClauses, ", ") + " WHERE id = ?"
	args = append(args, taskID)

	result, err := r.sqlite.ExecContext(ctx, query, args...)
	if err != nil {
		return err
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
