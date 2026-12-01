package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

type TaskFailedHandler struct {
	BaseHandler
}

func NewTaskFailedHandler(
	tasks TaskStateWriter,
	logger *logger.Logger,
) *TaskFailedHandler {
	return &TaskFailedHandler{
		BaseHandler: NewBaseHandler(tasks, logger),
	}
}

func (h *TaskFailedHandler) Handle(ctx context.Context, event events.Event) error {
	if err := h.tasks.MarkAsFailed(ctx, event.TaskID, eventError(event)); err != nil {
		h.logger.Error("failed to handle task failed event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	return h.enqueueAfterComplete(ctx, event.TaskID)
}
