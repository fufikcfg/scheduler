package loops

import (
	"context"
	"sync"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/obshandlers"
	"go.uber.org/zap"
)

// Observer
// Слушает состояние задач и обновляет их
type Observer struct {
	events   chan events.Event
	registry *obshandlers.HandlerRegistry
	logger   *logger.Logger

	mu     sync.RWMutex
	closed bool
	done   chan struct{}
}

func NewObserver(
	registry *obshandlers.HandlerRegistry,
	logger *logger.Logger,
) *Observer {
	return &Observer{
		events:   make(chan events.Event, 1000),
		registry: registry,
		logger:   logger,
		done:     make(chan struct{}),
	}
}

func (o *Observer) Send(event events.Event) {
	o.mu.RLock()
	closed := o.closed
	o.mu.RUnlock()
	if closed {
		o.logger.Warn("observer stopped, dropping event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
		)
		return
	}

	defer func() {
		if recover() != nil {
			o.logger.Warn("observer stopped, dropping event",
				zap.String("type", string(event.Type)),
				zap.Int64("task_id", event.TaskID),
			)
		}
	}()

	o.events <- event
	o.logger.Debug("event sent",
		zap.String("type", string(event.Type)),
		zap.Int64("task_id", event.TaskID),
	)
}

func (o *Observer) Listen() {
	defer close(o.done)
	o.logger.Info("observer started listening for events")

	for event := range o.events {
		o.processEvent(event)
	}

	o.logger.Info("observer stopped")
}

func (o *Observer) Stop() {
	o.mu.Lock()
	if !o.closed {
		o.closed = true
		close(o.events)
	}
	o.mu.Unlock()
	<-o.done
}

func (o *Observer) processEvent(event events.Event) {
	o.logger.Debug("processing event",
		zap.String("type", string(event.Type)),
		zap.Int64("task_id", event.TaskID),
	)

	handler, err := o.registry.GetHandler(event.Type)
	if err != nil {
		o.logger.Warn("no handler registered for event type",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return
	}

	if err := handler.Handle(context.Background(), event); err != nil {
		o.logger.Error("failed to process event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
	}
}
