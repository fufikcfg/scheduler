package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"go.uber.org/zap"
)

type TaskInterruptedHandler struct {
	BaseHandler
}

func NewTaskInterruptedHandler(
	svc *service.TasksService,
	logger *logger.Logger,
) *TaskInterruptedHandler {
	return &TaskInterruptedHandler{
		BaseHandler: NewBaseHandler(svc, logger),
	}
}

func (h *TaskInterruptedHandler) Handle(ctx context.Context, event events.Event) error {
	if err := h.service.MarkAsInterrupted(ctx, event.TaskID); err != nil {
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
	svc *service.TasksService,
	logger *logger.Logger,
) *TaskUnsupportedHandler {
	return &TaskUnsupportedHandler{
		BaseHandler: NewBaseHandler(svc, logger),
	}
}

func (h *TaskUnsupportedHandler) Handle(ctx context.Context, event events.Event) error {
	if err := h.service.MarkAsUnsupported(ctx, event.TaskID, eventError(event)); err != nil {
		h.logger.Error("failed to handle task unsupported event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}
	return nil
}
