package lifecycle

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
)

type TaskFinishedHandler struct {
	BaseHandler
}

func NewTaskFinishedHandler(
	tasks TaskStateWriter,
	logger *logger.Logger,
) *TaskFinishedHandler {
	return &TaskFinishedHandler{
		BaseHandler: NewBaseHandler(tasks, logger),
	}
}

func (h *TaskFinishedHandler) Handle(ctx context.Context, event events.Event) error {
	return h.completeTask(ctx, event, func(ctx context.Context) error {
		return h.tasks.MarkFinished(ctx, event.TaskID)
	})
}
