package handler

import (
	"fmt"
	"sync"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

type Registry struct {
	handlers map[string]Executor
	mu       sync.RWMutex
}

func NewHandlerRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]Executor),
	}
}

func (r *Registry) Register(taskType string, handler Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[taskType] = handler
}

func (r *Registry) GetHandler(taskType string) (Executor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler, exist := r.handlers[taskType]
	if !exist {
		return nil, fmt.Errorf("handler not found for task type: %s", taskType)
	}

	return handler, nil
}

func (r *Registry) ValidateConfig(taskType string, config *string) error {
	handler, err := r.GetHandler(taskType)
	if err != nil {
		return apperr.NewValidationError(apperr.FieldError{
			Name:    "type",
			Message: fmt.Sprintf("unknown task type %q", taskType),
		})
	}
	return handler.ValidateConfig(config)
}
