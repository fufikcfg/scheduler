package service

import "github.com/fufikcfg/scheduler/internal/tasks/domain"

func (s *TasksService) CreateTask(task domain.Task) (domain.Task, error) {
	return s.tasksRepository.CreateTask(task)
}
