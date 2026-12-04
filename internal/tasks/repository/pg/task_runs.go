package pg

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

const taskRunColumns = `
	id,
	task_id,
	started_at,
	finished_at,
	status,
	error_message,
	output_head
`

// InsertTaskRun — одна запись истории; вызывается из lifecycle на завершение
// запуска (success/failed/interrupted).
func (r *TasksRepository) InsertTaskRun(ctx context.Context, run domain.TaskRun) error {
	query := `
		INSERT INTO task_runs (
		    task_id, started_at, finished_at, status, error_message, output_head
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	_, err := r.pool.Exec(
		opCtx,
		query,
		run.TaskID,
		run.StartedAt,
		run.FinishedAt,
		run.Status,
		run.Error,
		run.OutputHead,
	)
	if err != nil {
		return fmt.Errorf("failed to insert task run: %w", err)
	}
	return nil
}

// ListTaskRuns — история запусков задачи, свежие первыми.
// COUNT(*) OVER () — как в ListTasks: total консистентен с выборкой.
func (r *TasksRepository) ListTaskRuns(
	ctx context.Context,
	filter domain.TaskRunListFilter,
) (domain.TaskRunListResult, error) {
	args := []any{filter.TaskID}
	query := `SELECT` + taskRunColumns + `, COUNT(*) OVER () AS total FROM task_runs
		WHERE task_id = $1 ORDER BY id DESC`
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
		return domain.TaskRunListResult{}, fmt.Errorf("failed to list task runs: %w", err)
	}
	defer rows.Close()

	result := domain.TaskRunListResult{Items: make([]domain.TaskRun, 0)}
	for rows.Next() {
		var run domain.TaskRun
		var total int64
		if err := rows.Scan(
			&run.ID,
			&run.TaskID,
			&run.StartedAt,
			&run.FinishedAt,
			&run.Status,
			&run.Error,
			&run.OutputHead,
			&total,
		); err != nil {
			return domain.TaskRunListResult{}, fmt.Errorf("failed to scan task run: %w", err)
		}
		result.Items = append(result.Items, run)
		result.Total = total
	}
	if err := rows.Err(); err != nil {
		return domain.TaskRunListResult{}, fmt.Errorf("failed to iterate task runs: %w", err)
	}

	return result, nil
}
