package loops

import (
	"context"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/repository/sqlite"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
	"go.uber.org/zap"
)

// SyncLoop
// отвечает за:
// периодическую сверку с хранилищем
// подхват новых/изменённых задач
// обновление heap
type SyncLoop struct {
	ctx     context.Context
	loop    time.Duration
	storage sqlite.SQLite
	heap    *minheap.TaskHeap
	logger  *logger.Logger
}

func NewSyncLoop(
	ctx context.Context,
	loop time.Duration,
	storage sqlite.SQLite,
	heap *minheap.TaskHeap,
	logger *logger.Logger,
) *SyncLoop {
	return &SyncLoop{
		ctx:     ctx,
		loop:    loop,
		storage: storage,
		heap:    heap,
		logger:  logger,
	}
}

func (sl *SyncLoop) Start() {
	sl.CheckoutStorage()
	timer := time.NewTimer(sl.loop * time.Second)
	defer timer.Stop()

	for {
		select {
		case <-sl.ctx.Done():
			sl.logger.Info("sync loops stopped")
			return
		case <-timer.C:
			sl.CheckoutStorage()
			timer.Reset(sl.loop * time.Second)
		}
	}
}

func (sl *SyncLoop) CheckoutStorage() {
	tasksRepository := repository.NewTasksRepository(sl.storage)
	tasks, err := tasksRepository.GetTasksDueWithin(sl.ctx, 300)
	if err != nil {
		sl.logger.Error("failed to get tasks from storage", zap.Error(err))
		return
	}

	if len(tasks) == 0 {
		sl.logger.Info("no tasks ready for worker")
		return
	}

	sl.logger.Info("found tasks to process", zap.Int("count", len(tasks)))

	for _, task := range tasks {
		if !sl.heap.Contains(task.ID) {
			sl.heap.PushTask(&task)
			sl.logger.Debug("added task to heap",
				zap.Int64("task_id", task.ID),
				zap.Int64("next_run_at", task.NextRunAt),
			)
		}
	}
}
