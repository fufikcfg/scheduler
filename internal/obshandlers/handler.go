package obshandlers

import (
	"context"
	"fmt"
	"sync"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"go.uber.org/zap"
)

// TaskStateWriter — операции жизненного цикла, которые нужны обработчикам событий.
// Конкретный *service.TasksService его удовлетворяет; пакет не импортирует service.
type TaskStateWriter interface {
	MarkAsStarted(ctx context.Context, taskID int64, instance string) error
	MarkAsFinished(ctx context.Context, taskID int64) error
	MarkAsFailed(ctx context.Context, taskID int64, errMsg string) error
	MarkAsInterrupted(ctx context.Context, taskID int64) error
	MarkAsUnsupported(ctx context.Context, taskID int64, errMsg string) error
	GetTask(ctx context.Context, taskID int64) (domain.Task, error)
	EnqueueAfterComplete(task domain.Task)
	ReleaseInFlight(taskID int64)
}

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
	tasks  TaskStateWriter
	logger *logger.Logger
}

func NewBaseHandler(tasks TaskStateWriter, logger *logger.Logger) BaseHandler {
	return BaseHandler{
		tasks:  tasks,
		logger: logger,
	}
}

func (h *BaseHandler) enqueueAfterComplete(ctx context.Context, taskID int64) error {
	task, err := h.tasks.GetTask(ctx, taskID)
	if err != nil {
		h.logger.Error("failed to reload task after complete",
			zap.Int64("task_id", taskID),
			zap.Error(err),
		)
		h.tasks.ReleaseInFlight(taskID)
		return err
	}

	h.tasks.EnqueueAfterComplete(task)
	return nil
}

func eventError(event events.Event) string {
	if event.Failed != nil && event.Failed.Err != nil {
		return event.Failed.Err.Error()
	}
	if event.Unsupported != nil && event.Unsupported.Err != nil {
		return event.Unsupported.Err.Error()
	}
	return ""
}
