package obshandlers

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
)

type TaskCreatedHandler struct {
	BaseHandler
}

func NewTaskCreatedHandler(
	svc *service.TasksService,
	logger *logger.Logger,
) *TaskCreatedHandler {
	return &TaskCreatedHandler{
		BaseHandler: NewBaseHandler(svc, logger),
	}
}

func (h *TaskCreatedHandler) Handle(ctx context.Context, event events.Event) error {
	return nil
}
