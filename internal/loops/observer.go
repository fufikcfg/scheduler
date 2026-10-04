package loops

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/obshandlers"
	"go.uber.org/zap"
)

// Observer
// Слушает состояние задач и обновляет их
type Observer struct {
	ctx      context.Context
	events   chan events.Event
	registry *obshandlers.HandlerRegistry
	logger   *logger.Logger
}

func NewObserver(
	ctx context.Context,
	registry *obshandlers.HandlerRegistry,
	logger *logger.Logger,
) *Observer {
	return &Observer{
		ctx:      ctx,
		events:   make(chan events.Event, 1000),
		registry: registry,
		logger:   logger,
	}
}

func (o *Observer) Send(event events.Event) {
	select {
	case o.events <- event:
		o.logger.Debug("event sent",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
		)
	case <-o.ctx.Done():
		o.logger.Warn("observer stopped, dropping event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
		)
	}
}

func (o *Observer) Listen() {
	o.logger.Info("observer started listening for events")

	for {
		select {
		case <-o.ctx.Done():
			o.logger.Info("observer stopped")
			return

		case event := <-o.events:
			o.processEvent(event)
		}
	}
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

	if err := handler.Handle(o.ctx, event); err != nil {
		o.logger.Error("failed to process event",
			zap.String("type", string(event.Type)),
			zap.Int64("task_id", event.TaskID),
			zap.Error(err),
		)
	}
}
