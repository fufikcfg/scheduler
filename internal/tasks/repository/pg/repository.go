package pg

import (
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
)

type TasksRepository struct {
	pool pool.Pool
}

func NewTasksRepository(p pool.Pool) *TasksRepository {
	return &TasksRepository{
		pool: p,
	}
}
