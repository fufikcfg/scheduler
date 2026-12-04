package pg

import (
	"context"
	"fmt"
	"strings"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (r *TasksRepository) ListTasks(ctx context.Context, filter domain.ListFilter) (domain.ListResult, error) {
	where, args := buildListWhere(filter)

	// COUNT(*) OVER () возвращает total по всей выборке в каждой строке —
	// один запрос вместо пары COUNT + SELECT без транзакции.
	query := `SELECT` + taskColumns + `, COUNT(*) OVER () AS total FROM tasks` + where +
		` ORDER BY next_run_at ASC, id ASC`
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", len(args)+1)
		args = append(args, filter.Offset)
	}

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	rows, err := r.pool.Query(opCtx, query, args...)
	if err != nil {
		return domain.ListResult{}, fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	result := domain.ListResult{Items: make([]domain.Task, 0)}
	for rows.Next() {
		task, total, err := scanTaskWithTotal(rows)
		if err != nil {
			return domain.ListResult{}, err
		}
		result.Items = append(result.Items, task)
		result.Total = total
	}
	if err := rows.Err(); err != nil {
		return domain.ListResult{}, fmt.Errorf("failed to iterate tasks: %w", err)
	}

	return result, nil
}

func buildListWhere(filter domain.ListFilter) (string, []any) {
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
