package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"go.uber.org/zap"
)

type TaskFinishedHandler struct {
	BaseHandler
}

func NewTaskFinishedHandler(
	svc *service.TasksService,
	logger *logger.Logger,
) *TaskFinishedHandler {
	return &TaskFinishedHandler{
		BaseHandler: NewBaseHandler(svc, logger),
	}
}

func (h *TaskFinishedHandler) Handle(ctx context.Context, event events.Event) error {
	intervalSec, ok := event.Data["interval_sec"].(int64)
	if !ok {
		intervalSec = 0
	}

	err := h.service.MarkAsFinished(ctx, event.TaskID, intervalSec)
	if err != nil {
		h.logger.Error("failed to handle task finished event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	task, err := h.service.GetTask(ctx, event.TaskID)
	if err != nil {
		h.logger.Error("failed to reload task after finish",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		h.service.ReleaseInFlight(event.TaskID)
		return err
	}

	h.service.EnqueueAfterComplete(task)
	return nil
}
