package loops

import (
	"context"
	"time"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/repository/sqlite"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/sqlite"
	"go.uber.org/zap"
)

// Observer
// Слушает состояние задач и обновляет их
type Observer struct {
	ctx     context.Context
	events  chan events.Event
	storage sqlite.SQLite
	logger  *logger.Logger
}

func NewObserver(ctx context.Context, storage sqlite.SQLite, logger *logger.Logger) *Observer {
	return &Observer{
		ctx:     ctx,
		events:  make(chan events.Event, 1000),
		storage: storage,
		logger:  logger,
	}
}

func (o *Observer) Send(event events.Event) {
	select {
	case o.events <- event:
		o.logger.Debug("event sent",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
		)
	default:
		o.logger.Warn("event channel full, dropping event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
		)
	}
}

func (o *Observer) Listen() {
	o.logger.Info("observer started listening for events")

	for {
		select {
		case <-o.ctx.Done():
			o.logger.Info("observer stopped")
			return

		case event := <-o.events:
			o.processEvent(event)
		}
	}
}

func (o *Observer) processEvent(event events.Event) {
	o.logger.Debug("processing event",
		zap.String("type", string(event.Type)),
		zap.Int64("task_id", event.TaskID),
	)

	tasksRepo := repository.NewTasksRepository(o.storage)

	switch event.Type {
	case events.EventTaskStarted:
		now := time.Now().Unix()
		err := tasksRepo.UpdateTaskStatus(o.ctx, event.TaskID, event.Status, map[string]any{
			"locked_by":  event.Data["worker_id"],
			"locked_at":  now,
			"updated_at": now,
		})
		if err != nil {
			o.logger.Error("failed to update task started",
				zap.Int64("task_id", event.TaskID),
				zap.Error(err),
			)
		}

	case events.EventTaskFinished:
		now := time.Now().Unix()
		nextRunAt := now
		if interval, ok := event.Data["interval_sec"].(int64); ok && interval > 0 {
			nextRunAt = now + interval
		}

		err := tasksRepo.UpdateTaskStatus(o.ctx, event.TaskID, event.Status, map[string]interface{}{
			"last_run_at": now,
			"next_run_at": nextRunAt,
			"last_error":  nil,
			"locked_by":   nil,
			"locked_at":   nil,
			"updated_at":  now,
		})
		if err != nil {
			o.logger.Error("failed to update task finished",
				zap.Int64("task_id", event.TaskID),
				zap.Error(err),
			)
		}

	case events.EventTaskFailed:
		now := time.Now().Unix()
		errMsg := ""
		if e, ok := event.Data["error"].(error); ok {
			errMsg = e.Error()
		}

		err := tasksRepo.UpdateTaskStatus(o.ctx, event.TaskID, event.Status, map[string]interface{}{
			"last_run_at": now,
			"last_error":  errMsg,
			"locked_by":   nil,
			"locked_at":   nil,
			"updated_at":  now,
		})
		if err != nil {
			o.logger.Error("failed to update task failed",
				zap.Int64("task_id", event.TaskID),
				zap.Error(err),
			)
		}
	default:
		o.logger.Warn("unknown event type",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
		)
	}
}
