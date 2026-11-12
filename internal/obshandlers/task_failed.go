package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"go.uber.org/zap"
)

type TaskFailedHandler struct {
	BaseHandler
}

func NewTaskFailedHandler(
	svc *service.TasksService,
	logger *logger.Logger,
) *TaskFailedHandler {
	return &TaskFailedHandler{
		BaseHandler: NewBaseHandler(svc, logger),
	}
}

func (h *TaskFailedHandler) Handle(ctx context.Context, event events.Event) error {
	if err := h.service.MarkAsFailed(ctx, event.TaskID, eventError(event)); err != nil {
		h.logger.Error("failed to handle task failed event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	return h.enqueueAfterComplete(ctx, event.TaskID)
}
