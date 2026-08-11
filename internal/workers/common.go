package workers

import (
	"context"
	"sync"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"go.uber.org/zap"
)

type Worker struct {
	ctx    context.Context
	logger *logger.Logger
	jobs   chan *domain.Task
	wg     sync.WaitGroup
}

func NewWorker(
	ctx context.Context,
	logger *logger.Logger,
	jobs chan *domain.Task,
) *Worker {
	return &Worker{
		ctx:    ctx,
		logger: logger,
		jobs:   jobs,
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
	w.logger.Debug("Task executed successfully", zap.Int64("task_id", task.ID))
}

func (w *Worker) wait() {
	w.wg.Wait()
}
