package loops

import (
	"context"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"go.uber.org/zap"
)

// SchedulerLoop
// отвечает за:
// выбор ближайшей задачи из heap
// ожидание её времени
// отправку в jobs
// пересчёт next_run_at или завершение
type SchedulerLoop struct {
	heap   *minheap.TaskHeap
	logger *logger.Logger
	jobs   chan *domain.Task
}

func NewSchedulerLoop(
	heap *minheap.TaskHeap,
	logger *logger.Logger,
	jobs chan *domain.Task,
) *SchedulerLoop {
	return &SchedulerLoop{
		heap:   heap,
		logger: logger,
		jobs:   jobs,
	}
}

func (sl *SchedulerLoop) Start(ctx context.Context) {
	sl.logger.Info("starting scheduler loops")

	for {
		select {
		case <-ctx.Done():
			sl.logger.Info("scheduler loops stopped")
			return
		default:
			// TODO: После выполнения надо слушать канал, который будет возвращать выполненные задачи, т.е. задачи надо как то обрабатывать после выполнения
			sl.processNextTask(ctx)
		}
	}
}

func (sl *SchedulerLoop) calcNextRunAt() {

}

func (sl *SchedulerLoop) processNextTask(ctx context.Context) {
	nextTask := sl.heap.Peek()
	if nextTask == nil {
		time.Sleep(1 * time.Second)
		return
	}

	now := time.Now().Unix()
	waitDuration := nextTask.NextRunAt - now

	if waitDuration > 0 {
		sl.logger.Debug("waiting seconds for task",
			zap.Int64("wait_duration", waitDuration),
			zap.Int64("next_task_id", nextTask.ID),
		)

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(waitDuration) * time.Second):
			// TODO: Отрефакторить, пока что это хуета как заглушка
		}
	}

	task := sl.heap.PopTask()
	if task == nil {
		return
	}

	select {
	case sl.jobs <- task:
		sl.logger.Debug("executing task",
			zap.Int64("task_id", task.ID),
			zap.String("task_name", task.Name),
		)

		if task.IntervalSec > 0 {
			task.NextRunAt = time.Now().Unix() + task.IntervalSec

			sl.heap.PushTask(task)
			sl.logger.Debug("task rescheduled",
				zap.Int64("task_id", task.ID),
				zap.Int64("next_run_id", task.NextRunAt))
		} else {
			sl.logger.Info("task completed (no interval)",
				zap.Int64("task_id", task.ID),
			)
		}

	case <-ctx.Done():
		sl.heap.PushTask(task)
		return
	}
}
