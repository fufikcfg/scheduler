package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"github.com/fufikcfg/scheduler/internal/utils/apputil"
	"go.uber.org/zap"
)

type TaskStartedHandler struct {
	BaseHandler
}

func NewTaskStartedHandler(
	service *service.TasksService,
	logger *logger.Logger,
) *TaskStartedHandler {
	return &TaskStartedHandler{
		BaseHandler: NewBaseHandler(service, logger),
	}
}

func (h *TaskStartedHandler) Handle(ctx context.Context, event events.Event) error {
	instName, _ := apputil.InstanceAppName{}.GetInstanceAppName()
	err := h.service.MarkAsStarted(ctx, event.TaskID, instName)
	if err != nil {
		h.logger.Error("failed to handle task started event",
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	return nil
}
