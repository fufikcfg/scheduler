package pg

import (
	"context"
	"fmt"
	"strings"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type ListFilter struct {
	Enabled      *bool
	Type         *string
	StatusID     *int64
	LastStatusID *int64
	Limit        int
	Offset       int
}

type ListResult struct {
	Items []domain.Task
	Total int64
}

func (r *TasksRepository) ListTasks(ctx context.Context, filter ListFilter) (ListResult, error) {
	where, args := buildListWhere(filter)

	countQuery := `SELECT COUNT(*) FROM tasks` + where
	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var total int64
	if err := r.pool.QueryRow(opCtx, countQuery, args...).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("failed to count tasks: %w", err)
	}

	query := `SELECT` + taskColumns + ` FROM tasks` + where +
		` ORDER BY next_run_at ASC, id ASC`
	listArgs := append([]any{}, args...)
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", len(listArgs)+1)
		listArgs = append(listArgs, filter.Limit)
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", len(listArgs)+1)
		listArgs = append(listArgs, filter.Offset)
	}

	rows, err := r.pool.Query(opCtx, query, listArgs...)
	if err != nil {
		return ListResult{}, fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return ListResult{}, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		logger.FromContext(ctx).Warn("failed to iterate pg rows")
		return ListResult{}, fmt.Errorf("failed to iterate tasks: %w", err)
	}

	return ListResult{Items: tasks, Total: total}, nil
}

func buildListWhere(filter ListFilter) (string, []any) {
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
	if filter.LastStatusID != nil {
		clauses = append(clauses, fmt.Sprintf("last_status_id = $%d", len(args)+1))
		args = append(args, *filter.LastStatusID)
	}

	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}
