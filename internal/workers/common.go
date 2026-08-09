package workers

import (
	"context"
	"fmt"
	"sync"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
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

func (w *Worker) Start(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		w.wg.Add(1)
		go w.run(i)
	}
}

func (w *Worker) run(id int) {
	defer w.wg.Done()

	w.logger.Info(fmt.Sprintf(
		"Worker %d started", id,
	))

	for {
		select {
		case <-w.ctx.Done():
			w.logger.Info(fmt.Sprintf(
				"Worker %d stopped", id,
			))

			w.wait()
			return
		case task := <-w.jobs:
			w.logger.Info(fmt.Sprintf(
				"Worker %d processing task %d: %s", id, task.ID, task.Name,
			))

			w.executeTask(task)
		}
	}
}

func (w *Worker) executeTask(task *domain.Task) {
	w.logger.Info(fmt.Sprintf(
		"Task %d executed successfully", task.ID,
	))
}

func (w *Worker) wait() {
	w.wg.Wait()
}
