package lifecycle

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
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
	err := h.completeTask(ctx, event, func(ctx context.Context) error {
		return h.tasks.MarkFinished(ctx, event.TaskID)
	})
	if err != nil {
		return err
	}
	h.recordRun(ctx, event, domain.RunStatusSuccess, nil)
	return nil
}
