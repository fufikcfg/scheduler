package obshandlers

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

type TaskStartedHandler struct {
	BaseHandler
}

func NewTaskStartedHandler(
	tasks TaskStateWriter,
	logger *logger.Logger,
) *TaskStartedHandler {
	return &TaskStartedHandler{
		BaseHandler: NewBaseHandler(tasks, logger),
	}
}

func (h *TaskStartedHandler) Handle(ctx context.Context, event events.Event) error {
	lockedBy := workerLockOwner(event)
	err := h.tasks.MarkAsStarted(ctx, event.TaskID, lockedBy)
	if err != nil {
		h.logger.Error("failed to handle task started event",
			zap.Int64("task_id", event.TaskID),
			zap.String("locked_by", lockedBy),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func workerLockOwner(event events.Event) string {
	if event.Started == nil {
		return "worker-unknown"
	}
	return fmt.Sprintf("worker-%d", event.Started.WorkerID)
}
