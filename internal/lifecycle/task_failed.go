package lifecycle

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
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
	err := h.completeTask(ctx, event, func(ctx context.Context) error {
		return h.tasks.MarkFailed(ctx, event.TaskID, eventError(event))
	})
	if err != nil {
		return err
	}
	msg := eventError(event)
	h.recordRun(ctx, event, domain.RunStatusFailed, &msg)
	return nil
}
