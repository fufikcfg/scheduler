package pg

import (
	"context"
	"errors"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/jackc/pgx/v5"
)

func (r *TasksRepository) GetTask(ctx context.Context, taskID int64) (domain.Task, error) {
	query := `SELECT` + taskColumns + ` FROM tasks WHERE id = $1`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	task, err := scanTask(r.pool.QueryRow(opCtx, query, taskID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, apperr.ErrNotFound
		}
		return domain.Task{}, fmt.Errorf("failed to get task: %w", err)
	}
	return task, nil
}

func (r *TasksRepository) GetTaskByName(ctx context.Context, name string) (domain.Task, error) {
	query := `SELECT` + taskColumns + ` FROM tasks WHERE name = $1`

	opCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	task, err := scanTask(r.pool.QueryRow(opCtx, query, name))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, apperr.ErrNotFound
		}
		return domain.Task{}, fmt.Errorf("failed to get task by name: %w", err)
	}
	return task, nil
}
