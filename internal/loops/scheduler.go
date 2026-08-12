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
	ctx    context.Context
	heap   *minheap.TaskHeap
	logger *logger.Logger
	jobs   chan *domain.Task
}

func NewSchedulerLoop(
	ctx context.Context,
	heap *minheap.TaskHeap,
	logger *logger.Logger,
	jobs chan *domain.Task,
) *SchedulerLoop {
	return &SchedulerLoop{
		ctx:    ctx,
		heap:   heap,
		logger: logger,
		jobs:   jobs,
	}
}

func (sl *SchedulerLoop) Start() {
	sl.logger.Info("Starting scheduler loops")

	for {
		select {
		case <-sl.ctx.Done():
			sl.logger.Info("Scheduler loops stopped")
			return

		default:
			// TODO: Пересчет тасок надо ебнуть, поменять подход с мб next_run_at или улучшить
			// TODO: Ща логика такая: задача залетает с интервалом 5 минут -> должна блокироваться (locked_at и locked_by) + меняться статус на running и удаляться из памяти
			// TODO: При создании хуярить в next_run_at unix timestamp когда она должна стартовать, сбрасыватьна след день к 00:00 и в интервал юзер дает время
			sl.processNextTask()
		}
	}
}

func (sl *SchedulerLoop) processNextTask() {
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
		case <-sl.ctx.Done():
			return
		case <-time.After(time.Duration(waitDuration) * time.Second):
			// TODO: Отрефакторить, пока что это хуета как заглушка
		}
	}

	task := sl.heap.PopTask()
	if task == nil {
		return
	}

	sl.logger.Debug("executing task",
		zap.Int64("task_id", task.ID),
		zap.String("task_name", task.Name),
	)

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

	case <-sl.ctx.Done():
		sl.heap.PushTask(task)
		return
	}
}
