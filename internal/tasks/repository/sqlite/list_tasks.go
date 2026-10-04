package sqlite

import (
	"context"
	"fmt"
	"strings"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type ListFilter struct {
	Enabled  *bool
	Type     *string
	StatusID *int64
}

func (r *TasksRepository) ListTasks(ctx context.Context, filter ListFilter) ([]domain.Task, error) {
	query := `SELECT` + taskColumns + ` FROM tasks`
	clauses := make([]string, 0, 3)
	args := make([]any, 0, 3)

	if filter.Enabled != nil {
		enabled := 0
		if *filter.Enabled {
			enabled = 1
		}
		clauses = append(clauses, "enabled = ?")
		args = append(args, enabled)
	}
	if filter.Type != nil && *filter.Type != "" {
		clauses = append(clauses, "type = ?")
		args = append(args, *filter.Type)
	}
	if filter.StatusID != nil {
		clauses = append(clauses, "status_id = ?")
		args = append(args, *filter.StatusID)
	}

	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY next_run_at ASC, id ASC"

	rows, err := r.sqlite.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			logger.FromContext(ctx).Warn("failed to close sqlite rows")
		}
	}()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate tasks: %w", err)
	}

	return tasks, nil
}
