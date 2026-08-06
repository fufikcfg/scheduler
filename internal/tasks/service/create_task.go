package service

import (
	"fmt"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func (s *TasksService) CreateTask(task domain.Task) (domain.Task, error) {
	taskRepo, err := s.tasksRepository.CreateTask(task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("failed create task: %w", err)
	}
	return taskRepo, nil
}
