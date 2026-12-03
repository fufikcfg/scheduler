package events

import (
	"context"
	"sync"

	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

type Handler interface {
	Handle(ctx context.Context, event Event) error
}

type HandlerRegistry interface {
	GetHandler(EventType) (Handler, error)
}

type Bus struct {
	events   chan Event
	registry HandlerRegistry
	logger   *logger.Logger

	mu     sync.RWMutex
	closed bool
	done   chan struct{}
}

func NewBus(
	registry HandlerRegistry,
	logger *logger.Logger,
) *Bus {
	return &Bus{
		events:   make(chan Event, 1000),
		registry: registry,
		logger:   logger,
		done:     make(chan struct{}),
	}
}

func (b *Bus) Send(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.closed {
		b.logger.Warn("event bus stopped, dropping event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
		)
		return
	}

	b.events <- event
	b.logger.Debug("event sent",
		zap.String("type", string(event.Type)),
		zap.Int64("task_id", event.TaskID),
	)
}

func (b *Bus) Listen() {
	defer close(b.done)
	b.logger.Info("event bus started listening for events")

	for event := range b.events {
		b.processEvent(event)
	}

	b.logger.Info("event bus stopped")
}

func (b *Bus) Stop() {
	b.mu.Lock()
	if !b.closed {
		b.closed = true
		close(b.events)
	}
	b.mu.Unlock()
	<-b.done
}

func (b *Bus) processEvent(event Event) {
	b.logger.Debug("processing event",
		zap.String("type", string(event.Type)),
		zap.Int64("task_id", event.TaskID),
	)

	handler, err := b.registry.GetHandler(event.Type)
	if err != nil {
		b.logger.Warn("no handler registered for event type",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
		return
	}

	if err := handler.Handle(context.Background(), event); err != nil {
		b.logger.Error("failed to process event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
	}
}
