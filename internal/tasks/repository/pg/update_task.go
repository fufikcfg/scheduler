package pg

import (
	"context"
	"fmt"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

var allowedUpdateFields = map[string]struct{}{
	"name":           {},
	"enabled":        {},
	"type":           {},
	"config":         {},
	"status_id":      {},
	"last_status_id": {},
	"interval_sec":   {},
	"next_run_at":    {},
	"last_run_at":    {},
	"last_error":     {},
	"updated_at":     {},
	"locked_by":      {},
	"locked_at":      {},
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
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", key, len(args)+1))
		args = append(args, value)
	}

	query := "UPDATE tasks SET " + strings.Join(setClauses, ", ") + fmt.Sprintf(" WHERE id = $%d", len(args)+1)
	args = append(args, taskID)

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
