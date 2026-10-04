package workers

import (
	"context"
	"fmt"
	"sync"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/loops"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/handler"
	"go.uber.org/zap"
)

type Worker struct {
	logger   *logger.Logger
	jobs     chan *domain.Task
	registry *handler.Registry
	observer *loops.Observer
	limit    int
	wg       sync.WaitGroup
}

func NewWorker(
	logger *logger.Logger,
	jobs chan *domain.Task,
	registry *handler.Registry,
	observer *loops.Observer,
	limit int,
) *Worker {
	return &Worker{
		logger:   logger,
		jobs:     jobs,
		registry: registry,
		observer: observer,
		limit:    limit,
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

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("stopping worker", zap.Int("worker_id", id))
			return
		case task, ok := <-w.jobs:
			if !ok {
				w.logger.Info("worker channel closed")
				return
			}
			w.logger.Debug("worker processing task",
				zap.Int("worker_id", id),
				zap.Int64("task_id", task.ID),
				zap.String("task_name", task.Name),
			)
			w.executeTask(ctx, task, id)
		}
	}
}

func (w *Worker) executeTask(ctx context.Context, task *domain.Task, workerID int) {
	taskHandler, err := w.registry.GetHandler(task.Type)
	if err != nil {
		w.logger.Error("failed to get handler",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
			zap.Error(err),
		)
		w.notifyFailed(task, err)
		return
	}

	data := make(map[string]any)
	data["worker_id"] = workerID

	w.logger.Debug("executing before hook", zap.Int64("task_id", task.ID))
	if err := taskHandler.Before(ctx, task, data); err != nil {
		w.logger.Error("Before hook failed",
			zap.Int64("task_id", task.ID),
			zap.Error(err),
		)
		w.notifyFailed(task, err)
		return
	}

	w.logger.Debug("executing main task", zap.Int64("task_id", task.ID))
	result, err := taskHandler.Execute(ctx, task, data)
	if err != nil || result == nil {
		w.logger.Error("execute failed",
			zap.Int64("task_id", task.ID),
			zap.Error(err),
		)
		if err == nil {
			err = fmt.Errorf("task handler returned no result")
		}
		result = &handler.TaskResult{
			Success: false,
			Error:   err,
		}
		w.notifyFailed(task, err)
	}

	w.logger.Debug("executing after hook", zap.Int64("task_id", task.ID))
	if err := taskHandler.After(ctx, task, result, data); err != nil {
		w.logger.Error("after hook failed",
			zap.Int64("task_id", task.ID),
			zap.Error(err),
		)
	}

	if result.Success {
		w.logger.Info("task executed successfully",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
		)
	} else {
		w.logger.Error("task execution failed",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
			zap.Error(result.Error),
		)
	}
}

func (w *Worker) notifyFailed(task *domain.Task, err error) {
	w.observer.Send(events.NewEvent(
		events.EventTaskFailed,
		task.ID,
		statuses.StatusFailed,
		map[string]any{
			"error":        err,
			"interval_sec": task.IntervalSec,
		},
	))
}

func (w *Worker) Stop() {
	w.logger.Info("stopping worker, close jobs channel and wait workers")
	close(w.jobs)
	w.wg.Wait()
}
