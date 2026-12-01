package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

type TaskInterruptedHandler struct {
	BaseHandler
}

func NewTaskInterruptedHandler(
	tasks TaskStateWriter,
	logger *logger.Logger,
) *TaskInterruptedHandler {
	return &TaskInterruptedHandler{
		BaseHandler: NewBaseHandler(tasks, logger),
	}
}

func (h *TaskInterruptedHandler) Handle(ctx context.Context, event events.Event) error {
	if err := h.tasks.MarkAsInterrupted(ctx, event.TaskID); err != nil {
		h.logger.Error("failed to handle task interrupted event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}
	return nil
}

type TaskUnsupportedHandler struct {
	BaseHandler
}

func NewTaskUnsupportedHandler(
	tasks TaskStateWriter,
	logger *logger.Logger,
) *TaskUnsupportedHandler {
	return &TaskUnsupportedHandler{
		BaseHandler: NewBaseHandler(tasks, logger),
	}
}

func (h *TaskUnsupportedHandler) Handle(ctx context.Context, event events.Event) error {
	if err := h.tasks.MarkAsUnsupported(ctx, event.TaskID, eventError(event)); err != nil {
		h.logger.Error("failed to handle task unsupported event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}
	return nil
}
