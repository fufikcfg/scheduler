package sqlite

import (
	"github.com/fufikcfg/scheduler/internal/repository/sqlite"
)

type TasksRepository struct {
	sqlite sqlite.SQLite
}

func NewTasksRepository(sqlite sqlite.SQLite) *TasksRepository {
	return &TasksRepository{
		sqlite: sqlite,
	}
}
