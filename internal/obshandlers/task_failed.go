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
	errMsg := ""
	if e, ok := event.Data["error"].(error); ok {
		errMsg = e.Error()
	}

	intervalSec, ok := event.Data["interval_sec"].(int64)
	if !ok {
		intervalSec = 0
	}

	err := h.service.MarkAsFailed(ctx, event.TaskID, errMsg, intervalSec)
	if err != nil {
		h.logger.Error("failed to handle task failed event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	task, err := h.service.GetTask(ctx, event.TaskID)
	if err != nil {
		h.logger.Error("failed to reload task after fail",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		h.service.ReleaseInFlight(event.TaskID)
		return err
	}

	h.service.EnqueueAfterComplete(task)
	return nil
}
