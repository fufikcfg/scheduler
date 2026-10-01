package sqlite

import (
	"context"
	"strings"
)

func (r *TasksRepository) UpdateTask(ctx context.Context, taskID int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}

	query := " UPDATE tasks SET "
	args := make([]interface{}, 0, len(fields)+1)
	setClauses := make([]string, 0, len(fields))

	for key, value := range fields {
		setClauses = append(setClauses, key+" = ?")
		args = append(args, value)
	}

	query += strings.Join(setClauses, ", ")
	query += " WHERE id = ?"
	args = append(args, taskID)

	_, err := r.sqlite.ExecContext(ctx, query, args...)
	return err
}
