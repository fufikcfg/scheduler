package workers

import (
	"context"
	"sync"
	"time"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/handler"
	"go.uber.org/zap"
)

type Worker struct {
	logger   *logger.Logger
	jobs     chan *domain.Task
	registry *handler.Registry
	sink     events.Sink
	limit    int
	grace    time.Duration
	wg       sync.WaitGroup
}

func NewWorker(
	logger *logger.Logger,
	jobs chan *domain.Task,
	registry *handler.Registry,
	sink events.Sink,
	limit int,
	grace time.Duration,
) *Worker {
	return &Worker{
		logger:   logger,
		jobs:     jobs,
		registry: registry,
		sink:     sink,
		limit:    limit,
		grace:    grace,
	}
}

func (w *Worker) Start(ctx context.Context) {
	for i := 0; i < w.limit; i++ {
		w.wg.Add(1)
		go w.run(ctx, i)
	}
}

func (w *Worker) run(ctx context.Context, id int) {
	defer w.wg.Done()
	w.logger.Debug("worker started", zap.Int("worker_id", id))

	for task := range w.jobs {
		w.logger.Debug("worker processing task",
			zap.Int("worker_id", id),
			zap.Int64("task_id", task.ID),
			zap.String("task_name", task.Name),
		)
		w.executeTask(ctx, task, id)
	}

	w.logger.Info("worker channel closed", zap.Int("worker_id", id))
}

func (w *Worker) executeTask(ctx context.Context, task *domain.Task, workerID int) {
	executor, err := w.registry.GetHandler(task.Type)
	if err != nil {
		w.logger.Error("no executor for task type, disabling task",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
			zap.Error(err),
		)
		w.sink.Send(events.NewEvent(
			events.EventTaskUnsupported,
			task.ID,
			statuses.StatusDisabled,
			map[string]any{"error": err},
		))
		return
	}

	w.sink.Send(events.NewEvent(
		events.EventTaskStarted,
		task.ID,
		statuses.StatusRunning,
		map[string]any{"worker_id": workerID},
	))

	execCtx, cancel := context.WithCancel(context.Background())
	watched := make(chan struct{})
	go w.cancelAfterGrace(ctx, execCtx, cancel, watched)

	result, execErr := executor.Execute(execCtx, *task)
	interrupted := execCtx.Err() == context.Canceled && ctx.Err() != nil
	cancel()
	<-watched

	switch {
	case interrupted:
		// Прервано остановкой процесса: это не ошибка задачи.
		// Обработчик вернёт задачу в PENDING с next_run_at = now.
		w.logger.Warn("task interrupted by shutdown, will run after restart",
			zap.Int64("task_id", task.ID),
			zap.String("task_name", task.Name),
		)
		w.sink.Send(events.NewEvent(
			events.EventTaskInterrupted,
			task.ID,
			statuses.StatusPending,
			nil,
		))
	case execErr != nil:
		w.logger.Error("task execution failed",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
			zap.Error(execErr),
		)
		w.logResult(task, result)
		w.sink.Send(events.NewEvent(
			events.EventTaskFailed,
			task.ID,
			statuses.StatusFailed,
			map[string]any{"error": execErr},
		))
	default:
		w.logger.Info("task executed successfully",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
		)
		w.logResult(task, result)
		w.sink.Send(events.NewEvent(
			events.EventTaskFinished,
			task.ID,
			statuses.StatusSuccess,
			nil,
		))
	}
}

func (w *Worker) cancelAfterGrace(
	ctx context.Context,
	execCtx context.Context,
	cancel context.CancelFunc,
	watched chan<- struct{},
) {
	defer close(watched)
	select {
	case <-execCtx.Done():
		return
	case <-ctx.Done():
	}
	timer := time.NewTimer(w.grace)
	defer timer.Stop()
	select {
	case <-execCtx.Done():
	case <-timer.C:
		cancel()
	}
}

func (w *Worker) logResult(task *domain.Task, result handler.Result) {
	fields := make([]zap.Field, 0, len(result.Meta)+3)
	fields = append(fields,
		zap.Int64("task_id", task.ID),
		zap.String("task_name", task.Name),
	)
	for key, value := range result.Meta {
		fields = append(fields, zap.Any(key, value))
	}
	if result.Output != "" {
		fields = append(fields, zap.String("output", result.Output))
	}
	if len(fields) > 2 {
		w.logger.Info("task output", fields...)
	}
}

func (w *Worker) Stop() {
	w.logger.Info("stopping worker, close jobs channel and wait workers")
	close(w.jobs)
	w.wg.Wait()
}
