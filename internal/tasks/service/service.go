package service

import (
	"context"

	"github.com/fufikcfg/scheduler/internal/minheap"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	repository "github.com/fufikcfg/scheduler/internal/tasks/repository/pg"
)

type ConfigValidator interface {
	ValidateConfig(taskType string, config *string) error
}

type TasksService struct {
	tasksRepository TasksRepository
	heap            *minheap.TaskHeap
	handlers        ConfigValidator
}

type TasksRepository interface {
	CreateTask(task domain.Task) (domain.Task, bool, error)
	GetTask(ctx context.Context, taskID int64) (domain.Task, error)
	ListTasks(ctx context.Context, filter repository.ListFilter) (repository.ListResult, error)
	GetTasksDueWithin(ctx context.Context, seconds int) ([]domain.Task, error)
	UpdateTask(ctx context.Context, taskID int64, fields map[string]any) error
	CompleteTask(ctx context.Context, taskID int64, lastStatus statuses.StatusID, errMsg *string, now int64) error
	ReleaseClaimToPending(ctx context.Context, taskID int64, now int64) error
	DeleteTask(ctx context.Context, taskID int64) error
	UnlockStaleTasks(ctx context.Context, olderThanUnix int64) (int64, error)
	ClaimTask(ctx context.Context, taskID int64, lockedBy string, now int64) (bool, error)
	ReleaseClaim(ctx context.Context, taskID int64, lockedBy string, now int64) error
}

func NewTasksService(
	tasksRepository TasksRepository,
	heap *minheap.TaskHeap,
	handlers ConfigValidator,
) *TasksService {
	return &TasksService{
		tasksRepository: tasksRepository,
		heap:            heap,
		handlers:        handlers,
	}
}
