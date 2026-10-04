package handler

import (
	"fmt"
	"sync"
)

type Registry struct {
	handlers map[string]TaskHandler
	mu       sync.RWMutex
}

func NewHandlerRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]TaskHandler),
	}
}

func (r *Registry) Register(taskType string, handler TaskHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[taskType] = handler
}

func (r *Registry) GetHandler(taskType string) (TaskHandler, error) {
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
		return fmt.Errorf("unknown task type %q", taskType)
	}
	return handler.ValidateConfig(config)
}
