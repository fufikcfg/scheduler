package obshandlers

import (
	"context"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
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
	lockedBy := workerLockOwner(event.Data)
	err := h.service.MarkAsStarted(ctx, event.TaskID, lockedBy)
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

func workerLockOwner(data map[string]any) string {
	if data == nil {
		return "worker-unknown"
	}
	switch id := data["worker_id"].(type) {
	case int:
		return fmt.Sprintf("worker-%d", id)
	case int64:
		return fmt.Sprintf("worker-%d", id)
	case float64:
		return fmt.Sprintf("worker-%d", int(id))
	default:
		return "worker-unknown"
	}
}
