package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

type TaskFinishedHandler struct {
	BaseHandler
}

func NewTaskFinishedHandler(
	tasks TaskStateWriter,
	logger *logger.Logger,
) *TaskFinishedHandler {
	return &TaskFinishedHandler{
		BaseHandler: NewBaseHandler(tasks, logger),
	}
}

func (h *TaskFinishedHandler) Handle(ctx context.Context, event events.Event) error {
	if err := h.tasks.MarkAsFinished(ctx, event.TaskID); err != nil {
		h.logger.Error("failed to handle task finished event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	return h.enqueueAfterComplete(ctx, event.TaskID)
}
