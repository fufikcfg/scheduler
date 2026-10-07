package pg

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
		clauses = append(clauses, fmt.Sprintf("enabled = $%d", len(args)+1))
		args = append(args, *filter.Enabled)
	}
	if filter.Type != nil && *filter.Type != "" {
		clauses = append(clauses, fmt.Sprintf("type = $%d", len(args)+1))
		args = append(args, *filter.Type)
	}
	if filter.StatusID != nil {
		clauses = append(clauses, fmt.Sprintf("status_id = $%d", len(args)+1))
		args = append(args, *filter.StatusID)
	}

	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY next_run_at ASC, id ASC"

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	rows, err := r.pool.Query(opCtx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		logger.FromContext(ctx).Warn("failed to iterate pg rows")
		return nil, fmt.Errorf("failed to iterate tasks: %w", err)
	}

	return tasks, nil
}
