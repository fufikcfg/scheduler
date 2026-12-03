package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (s *TasksService) CreateTask(ctx context.Context, task domain.Task) (domain.Task, bool, error) {
	if err := s.validateTask(task); err != nil {
		return domain.Task{}, false, err
	}

	now := time.Now().Unix()
	task.CreatedAt = now
	task.UpdatedAt = now
	task.NextRunAt = now + task.IntervalSec
	if task.Enabled {
		task.StatusID = statuses.StatusPending
	} else {
		task.StatusID = statuses.StatusDisabled
	}

	created, inserted, err := s.tasksRepository.CreateTask(ctx, task)
	if err != nil {
		return domain.Task{}, false, fmt.Errorf("failed create task: %w", err)
	}

	if !inserted {
		// Задача с таким name уже есть: идентичное определение — вернуть
		// существующую (идемпотентность), отличающееся — конфликт, иначе
		// клиент считает, что создал новую задачу, а получил чужую.
		if !SameDefinition(created, task) {
			return domain.Task{}, false, fmt.Errorf(
				"%w: task with name %q already exists with a different definition",
				apperr.ErrConflict, task.Name,
			)
		}
		return created, false, nil
	}

	if created.Enabled {
		s.heap.Upsert(&created)
	}
	return created, true, nil
}

func (s *TasksService) validateTask(task domain.Task) error {
	var fields []apperr.FieldError

	if strings.TrimSpace(task.Name) == "" {
		fields = append(fields, apperr.FieldError{
			Name:    "name",
			Message: "name is required",
		})
	}
	if strings.TrimSpace(task.Type) == "" {
		fields = append(fields, apperr.FieldError{
			Name:    "type",
			Message: "type is required",
		})
	}
	if task.IntervalSec < 0 {
		fields = append(fields, apperr.FieldError{
			Name:    "intervalSec",
			Message: "intervalSec must be >= 0",
		})
	}

	if len(fields) == 0 {
		// Конфиг валидируем, только когда известен тип.
		if err := s.handlers.ValidateConfig(task.Type, task.Config); err != nil {
			var ve *apperr.ValidationError
			if errors.As(err, &ve) {
				fields = append(fields, ve.Fields...)
			} else {
				fields = append(fields, apperr.FieldError{
					Name:    "config",
					Message: err.Error(),
				})
			}
		}
	}

	if len(fields) > 0 {
		return apperr.NewValidationError(fields...)
	}
	return nil
}
