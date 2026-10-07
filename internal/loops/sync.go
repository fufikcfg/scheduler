package loops

import (
	"context"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"go.uber.org/zap"
)

// SyncLoop
// отвечает за:
// периодическую сверку с хранилищем
// подхват новых/изменённых задач
// снятие stale lock
// обновление heap
type SyncLoop struct {
	ctx         context.Context
	loop        time.Duration
	lockTimeout time.Duration
	tasks       *service.TasksService
	heap        *minheap.TaskHeap
	logger      *logger.Logger
	done        chan struct{}
}

func NewSyncLoop(
	ctx context.Context,
	loop time.Duration,
	lockTimeout time.Duration,
	tasks *service.TasksService,
	heap *minheap.TaskHeap,
	logger *logger.Logger,
) *SyncLoop {
	return &SyncLoop{
		ctx:         ctx,
		loop:        loop,
		lockTimeout: lockTimeout,
		tasks:       tasks,
		heap:        heap,
		logger:      logger,
		done:        make(chan struct{}),
	}
}

func (sl *SyncLoop) CheckoutStorage() {
	if sl.ctx.Err() != nil {
		return
	}

	if sl.lockTimeout > 0 {
		olderThan := time.Now().Unix() - int64(sl.lockTimeout.Seconds())
		unlocked, err := sl.tasks.UnlockStale(sl.ctx, olderThan)
		if err != nil {
			if sl.ctx.Err() != nil {
				return
			}
			sl.logger.Error("failed to unlock stale tasks", zap.Error(err))
			sl.heap.ExpireInFlight(olderThan)
		} else if unlocked > 0 {
			sl.logger.Warn("unlocked stale tasks",
				zap.Int64("count", unlocked),
				zap.Duration("lock_timeout", sl.lockTimeout),
			)
		}
	}

	if sl.ctx.Err() != nil {
		return
	}

	tasks, err := sl.tasks.GetTasksDueWithin(sl.ctx, int(sl.loop.Seconds()))
	if err != nil {
		if sl.ctx.Err() != nil {
			return
		}
		sl.logger.Error("failed to get tasks from storage", zap.Error(err))
		return
	}

	if len(tasks) == 0 {
		sl.logger.Info("no tasks ready for worker")
		return
	}

	sl.logger.Info("found tasks to process", zap.Int("count", len(tasks)))

	for i := range tasks {
		task := tasks[i]
		inFlight := sl.heap.IsInFlight(task.ID)
		scheduled := sl.heap.Get(task.ID)
		if !ShouldAdopt(inFlight, scheduled, task) {
			if inFlight {
				sl.logger.Debug("skip task already in flight",
					zap.Int64("task_id", task.ID),
				)
			} else if scheduled != nil && (scheduled.UpdatedAt > task.UpdatedAt || task.NextRunAt < scheduled.NextRunAt) {
				sl.logger.Debug("skip stale task from storage",
					zap.Int64("task_id", task.ID),
					zap.Int64("stored_next_run_at", task.NextRunAt),
					zap.Int64("scheduled_next_run_at", scheduled.NextRunAt),
				)
			}
			continue
		}

		sl.heap.Upsert(&task)
		sl.logger.Debug("added task to heap",
			zap.Int64("task_id", task.ID),
			zap.Int64("next_run_at", task.NextRunAt),
		)
	}
}

// ShouldAdopt говорит, можно ли заменить запись в heap строкой из БД.
// Строка со старым next_run_at не должна откатывать уже сдвинутый запуск.
// Более старый снимок БД не должен затирать свежий run-now.
// Задача в полёте не ставится повторно: в БД у неё ещё прошлый next_run_at.
func ShouldAdopt(inFlight bool, scheduled *domain.Task, stored domain.Task) bool {
	if inFlight {
		return false
	}
	if scheduled == nil {
		return true
	}
	if scheduled.UpdatedAt > stored.UpdatedAt {
		return false
	}
	if stored.UpdatedAt == scheduled.UpdatedAt && stored.NextRunAt <= scheduled.NextRunAt {
		return false
	}
	return true
}

func (sl *SyncLoop) Start() {
	defer close(sl.done)

	sl.CheckoutStorage()
	ticker := time.NewTicker(sl.loop)
	defer ticker.Stop()

	for {
		select {
		case <-sl.ctx.Done():
			sl.logger.Info("sync loops stopped")
			return
		case <-ticker.C:
			sl.CheckoutStorage()
		}
	}
}

func (sl *SyncLoop) Wait() {
	<-sl.done
}
