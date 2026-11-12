package obshandlers

import (
	"context"
	"fmt"
	"sync"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	"go.uber.org/zap"
)

type EventHandler interface {
	Handle(ctx context.Context, event events.Event) error
}

type HandlerRegistry struct {
	handlers map[events.EventType]EventHandler
	mu       sync.RWMutex
	logger   *logger.Logger
}

func NewHandlerRegistry(logger *logger.Logger) *HandlerRegistry {
	return &HandlerRegistry{
		handlers: make(map[events.EventType]EventHandler),
		logger:   logger,
	}
}

func (r *HandlerRegistry) Register(eventType events.EventType, handler EventHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[eventType] = handler
}

func (r *HandlerRegistry) GetHandler(eventType events.EventType) (EventHandler, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler, exists := r.handlers[eventType]
	if !exists {
		return nil, fmt.Errorf("handler not found for event type: %s", eventType)
	}

	return handler, nil
}

type BaseHandler struct {
	service *service.TasksService
	logger  *logger.Logger
}

func NewBaseHandler(service *service.TasksService, logger *logger.Logger) BaseHandler {
	return BaseHandler{
		service: service,
		logger:  logger,
	}
}

func (h *BaseHandler) enqueueAfterComplete(ctx context.Context, taskID int64) error {
	task, err := h.service.GetTask(ctx, taskID)
	if err != nil {
		h.logger.Error("failed to reload task after complete",
			zap.Int64("task_id", taskID),
			zap.Error(err),
		)
		h.service.ReleaseInFlight(taskID)
		return err
	}

	h.service.EnqueueAfterComplete(task)
	return nil
}

func eventError(event events.Event) string {
	if e, ok := event.Data["error"].(error); ok {
		return e.Error()
	}
	return ""
}
