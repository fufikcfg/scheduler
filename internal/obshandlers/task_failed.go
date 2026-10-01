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
	service *service.TasksService,
	logger *logger.Logger,
) *TaskFailedHandler {
	return &TaskFailedHandler{
		BaseHandler: NewBaseHandler(service, logger),
	}
}

func (h *TaskFailedHandler) Handle(ctx context.Context, event events.Event) error {
	errMsg := ""
	if e, ok := event.Data["error"].(error); ok {
		errMsg = e.Error()
	}

	err := h.service.MarkAsFailed(ctx, event.TaskID, errMsg)
	if err != nil {
		h.logger.Error("failed to handle task failed event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	return nil
}
