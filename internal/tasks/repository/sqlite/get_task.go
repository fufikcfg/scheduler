package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (r *TasksRepository) GetTask(ctx context.Context, taskID int64) (domain.Task, error) {
	query := `SELECT` + taskColumns + ` FROM tasks WHERE id = ?`
	task, err := scanTask(r.sqlite.QueryRowContext(ctx, query, taskID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Task{}, apperr.ErrNotFound
		}
		return domain.Task{}, fmt.Errorf("failed to get task: %w", err)
	}
	return task, nil
}
