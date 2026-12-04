package service

import (
	"context"
	"time"

	"github.com/fufikcfg/scheduler/internal/schedule"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type ConfigValidator interface {
	ValidateConfig(taskType string, config *string) error
}

type TasksService struct {
	tasksRepository TasksRepository
	heap            *schedule.TaskQueue
	handlers        ConfigValidator
}

type TasksRepository interface {
	CreateTask(ctx context.Context, task domain.Task) (domain.Task, bool, error)
	GetTask(ctx context.Context, taskID int64) (domain.Task, error)
	ListTasks(ctx context.Context, filter domain.ListFilter) (domain.ListResult, error)
	GetTasksDueWithin(ctx context.Context, within time.Duration) ([]domain.Task, error)
	MarkStarted(ctx context.Context, taskID int64, owner string, now int64) error
	MarkUnsupported(ctx context.Context, taskID int64, errMsg string, now int64) error
	SetEnabled(ctx context.Context, taskID int64, enabled bool, now int64) error
	Reschedule(ctx context.Context, taskID int64, nextRunAt, now int64) error
	UpdateDefinition(ctx context.Context, taskID int64, update domain.TaskUpdate) error
	CompleteTask(ctx context.Context, taskID int64, lastStatus statuses.StatusID, errMsg *string, now int64) error
	ReleaseClaimToPending(ctx context.Context, taskID int64, now int64) error
	DeleteTask(ctx context.Context, taskID int64) error
	UnlockStaleTasks(ctx context.Context, olderThanUnix int64) (int64, error)
	ClaimTask(ctx context.Context, taskID int64, lockedBy string, now int64) (bool, error)
	ReleaseClaim(ctx context.Context, taskID int64, lockedBy string, now int64) error
	InsertTaskRun(ctx context.Context, run domain.TaskRun) error
	ListTaskRuns(ctx context.Context, filter domain.TaskRunListFilter) (domain.TaskRunListResult, error)
}

func NewTasksService(
	tasksRepository TasksRepository,
	heap *schedule.TaskQueue,
	handlers ConfigValidator,
) *TasksService {
	return &TasksService{
		tasksRepository: tasksRepository,
		heap:            heap,
		handlers:        handlers,
	}
}
