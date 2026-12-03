package lifecycle

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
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
	return h.completeTask(ctx, event, func(ctx context.Context) error {
		return h.tasks.MarkFailed(ctx, event.TaskID, eventError(event))
	})
}
