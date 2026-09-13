package sqlite

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/statuses"
)

func (r *TasksRepository) UpdateTaskStatus(ctx context.Context, taskID int64, statusID statuses.StatusID, fields map[string]any) error {
	query := "UPDATE tasks SET status_id = ?, "

	args := []interface{}{statusID}
	var setClauses []string

	for key, value := range fields {
		setClauses = append(setClauses, key+" = ?")
		args = append(args, value)
	}

	query += joinStrings(setClauses, ", ")
	query += " WHERE id = ?"
	args = append(args, taskID)

	_, err := r.sqlite.ExecContext(ctx, query, args...)
	return err
}

func joinStrings(str []string, sep string) string {
	result := ""
	for i, s := range str {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
