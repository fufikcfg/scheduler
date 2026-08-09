package loops

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/repository/sqlite"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
)

// SyncLoop
// отвечает за:
// периодическую сверку с хранилищем
// подхват новых/изменённых задач
// обновление heap
type SyncLoop struct {
	ctx     context.Context
	storage sqlite.SQLite
	heap    *minheap.TaskHeap
	logger  *logger.Logger
}

func NewSyncLoop(
	ctx context.Context,
	storage sqlite.SQLite,
	heap *minheap.TaskHeap,
	logger *logger.Logger,
) *SyncLoop {
	return &SyncLoop{
		ctx:     ctx,
		storage: storage,
		heap:    heap,
		logger:  logger,
	}
}

func (sl *SyncLoop) Start() {
	sl.CheckoutStorage()

	for {
		select {
		case <-sl.ctx.Done():
			sl.logger.Info("Sync loops stopped")
			return
		}
	}
}

func (sl *SyncLoop) CheckoutStorage() {
	tasksRepository := repository.NewTasksRepository(sl.storage)
	tasks, err := tasksRepository.GetTasksDueWithin(sl.ctx, 300)
	if err != nil {
		sl.logger.Error(fmt.Sprintf(
			"Failed to get tasks from storage: %v", err,
		))
		return
	}

	if len(tasks) == 0 {
		sl.logger.Info("No tasks found in storage")
		return
	}

	sl.logger.Info(fmt.Sprintf(
		"Found %d tasks to process", len(tasks),
	))

	for _, task := range tasks {
		if !sl.heap.Contains(task.ID) {
			sl.heap.PushTask(&task)
			sl.logger.Info(fmt.Sprintf(
				"Added task %d to heap, NextRunAt: %d", task.ID, task.NextRunAt,
			))
		}
	}
}
