package lifecycle

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"go.uber.org/zap"
)

// TaskStateWriter — операции жизненного цикла, которые нужны обработчикам событий.
// Конкретный *service.TasksService его удовлетворяет; пакет не импортирует service.
type TaskStateWriter interface {
	MarkStarted(ctx context.Context, taskID int64, instance string) error
	MarkFinished(ctx context.Context, taskID int64) error
	MarkFailed(ctx context.Context, taskID int64, errMsg string) error
	MarkInterrupted(ctx context.Context, taskID int64) error
	MarkUnsupported(ctx context.Context, taskID int64, errMsg string) error
	GetTask(ctx context.Context, taskID int64) (domain.Task, error)
	EnqueueAfterComplete(task domain.Task)
	ReleaseInFlight(taskID int64)
	RecordTaskRun(ctx context.Context, run domain.TaskRun) error
}

// EventHandler — обработчик события; алиас к events.Handler, чтобы
// HandlerRegistry удовлетворял events.HandlerRegistry без импорта lifecycle в events.
type EventHandler = events.Handler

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

// completeTask — общая часть finished/failed: зафиксировать исход и вернуть задачу в план.
func (h *BaseHandler) completeTask(ctx context.Context, event events.Event, mark func(ctx context.Context) error) error {
	if err := mark(ctx); err != nil {
		h.logger.Error("failed to handle task completion event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return err
	}

	return h.enqueueAfterComplete(ctx, event.TaskID)
}

// recordRun пишет завершившийся запуск в историю (task_runs). Метки и вывод
// приходят в событии от воркера — точнее, чем перевосстанавливать их из
// задачи после mark (locked_at к этому моменту уже снят). Ошибка записи
// логируется, но не проваливает обработку: состояние задачи уже
// зафиксировано, история — вторичный журнал.
//
// task_unsupported сюда не попадает осознанно: исполнение не начиналось,
// факт фиксируется состоянием задачи (DISABLED + last_error).
func (h *BaseHandler) recordRun(ctx context.Context, event events.Event, status string, errMsg *string) {
	run := domain.TaskRun{
		TaskID:     event.TaskID,
		Status:     status,
		FinishedAt: time.Now().Unix(),
		Error:      errMsg,
	}

	var startedAt, finishedAt *int64
	var output string
	switch {
	case event.Finished != nil:
		startedAt = &event.Finished.StartedAt
		finishedAt = &event.Finished.FinishedAt
		output = event.Finished.Output
	case event.Failed != nil:
		startedAt = &event.Failed.StartedAt
		finishedAt = &event.Failed.FinishedAt
		output = event.Failed.Output
	case event.Interrupted != nil:
		startedAt = &event.Interrupted.StartedAt
		finishedAt = &event.Interrupted.FinishedAt
	}
	if startedAt != nil && *startedAt > 0 {
		run.StartedAt = startedAt
	}
	if finishedAt != nil && *finishedAt > 0 {
		run.FinishedAt = *finishedAt
	}
	if output != "" {
		run.OutputHead = &output
	}

	if err := h.tasks.RecordTaskRun(ctx, run); err != nil {
		h.logger.Error("failed to record task run",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
	}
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
