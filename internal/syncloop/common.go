package syncloop

import (
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/repository/sqlite"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

// SyncLoop
// отвечает за:
// периодическую сверку с хранилищем
// подхват новых/изменённых задач
// обновление heap
type SyncLoop struct {
	storage sqlite.SQLite
	tasks   domain.Task
	heap    minheap.TaskHeap
	logger  *logger.Logger
}

func NewSyncLoop(
	storage sqlite.SQLite,
	tasks domain.Task,
	heap minheap.TaskHeap,
	logger *logger.Logger,
) *SyncLoop {
	return &SyncLoop{
		storage: storage,
		tasks:   tasks,
		heap:    heap,
		logger:  logger,
	}
}

func (sl *SyncLoop) Start() {
	//repo := repository.NewTasksRepository(sl.storage)
	// TODO: Написать запрос get_tasks.go
}

func (sl *SyncLoop) CheckoutStorage() {}
