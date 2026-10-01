package service

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type TasksService struct {
	tasksRepository TasksRepository
}

type TasksRepository interface {
	CreateTask(task domain.Task) (domain.Task, error)
	GetTasksDueWithin(ctx context.Context, seconds int) ([]domain.Task, error)
	UpdateTask(ctx context.Context, taskID int64, fields map[string]any) error
}

func NewTasksService(tasksRepository TasksRepository) *TasksService {
	return &TasksService{
		tasksRepository: tasksRepository,
	}
}
