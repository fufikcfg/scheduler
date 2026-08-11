package workers

import (
	"context"
	"sync"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/handler"
	"go.uber.org/zap"
)

type Worker struct {
	ctx      context.Context
	logger   *logger.Logger
	jobs     chan *domain.Task
	registry *handler.Registry
	wg       sync.WaitGroup
}

func NewWorker(
	ctx context.Context,
	logger *logger.Logger,
	jobs chan *domain.Task,
	registry *handler.Registry,
) *Worker {
	return &Worker{
		ctx:      ctx,
		logger:   logger,
		jobs:     jobs,
		registry: registry,
	}
}

func (w *Worker) Start(workerLimit int) {
	for i := 0; i < workerLimit; i++ {
		w.wg.Add(1)
		go w.run(i)
	}
}

func (w *Worker) run(id int) {
	defer w.wg.Done()
	w.logger.Debug("Worker started", zap.Int("worker_id", id))

	for {
		select {
		case <-w.ctx.Done():
			w.logger.Info("Stopping worker", zap.Int("worker_id", id))
			w.wait()
			return
		case task := <-w.jobs:
			w.logger.Debug("Worker processing task",
				zap.Int("worker_id", id),
				zap.Int64("task_id", task.ID),
				zap.String("task_name", task.Name),
			)

			w.executeTask(task)
		}
	}
}

func (w *Worker) executeTask(task *domain.Task) {
	taskHandler, err := w.registry.GetHandler(task.Type)
	if err != nil {
		w.logger.Error("Failed to get handler",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
			zap.Error(err),
		)
		return
	}

	data := make(map[string]any)

	w.logger.Debug("Executing Before hook", zap.Int64("task_id", task.ID))
	if err := taskHandler.Before(w.ctx, task, data); err != nil {
		w.logger.Error("Before hook failed",
			zap.Int64("task_id", task.ID),
			zap.Error(err),
		)
		return
	}

	w.logger.Debug("Executing main task", zap.Int64("task_id", task.ID))
	result, err := taskHandler.Execute(w.ctx, task, data)
	if err != nil {
		w.logger.Error("Execute failed",
			zap.Int64("task_id", task.ID),
			zap.Error(err),
		)
		result = &handler.TaskResult{
			Success: false,
			Error:   err,
		}
	}

	w.logger.Debug("Executing After hook", zap.Int64("task_id", task.ID))
	if err := taskHandler.After(w.ctx, task, result, data); err != nil {
		w.logger.Error("After hook failed",
			zap.Int64("task_id", task.ID),
			zap.Error(err),
		)
	}

	if result.Success {
		w.logger.Info("Task executed successfully",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
		)
	} else {
		w.logger.Error("Task execution failed",
			zap.Int64("task_id", task.ID),
			zap.String("task_type", task.Type),
			zap.Error(result.Error),
		)
	}
}
func (w *Worker) wait() {
	w.wg.Wait()
}
