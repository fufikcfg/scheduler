package service

import "github.com/fufikcfg/scheduler/internal/tasks/domain"

type TasksService struct {
	tasksRepository TasksRepository
}

type TasksRepository interface {
	CreateTask(task domain.Task) (domain.Task, error)
}

func NewTasksService(tasksRepository TasksRepository) *TasksService {
	return &TasksService{tasksRepository: tasksRepository}
}
