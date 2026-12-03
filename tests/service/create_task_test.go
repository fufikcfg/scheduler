package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/schedule"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
)

// fakeRepo — заглушка TasksRepository: реализован только CreateTask,
// через который service получает «уже существующую» задачу.
type fakeRepo struct {
	existing *domain.Task
}

func (f *fakeRepo) CreateTask(_ context.Context, task domain.Task) (domain.Task, bool, error) {
	if f.existing != nil {
		return *f.existing, false, nil
	}
	task.ID = 1
	return task, true, nil
}

func (f *fakeRepo) GetTask(context.Context, int64) (domain.Task, error) {
	panic("not implemented")
}

func (f *fakeRepo) ListTasks(context.Context, domain.ListFilter) (domain.ListResult, error) {
	panic("not implemented")
}

func (f *fakeRepo) GetTasksDueWithin(context.Context, time.Duration) ([]domain.Task, error) {
	panic("not implemented")
}

func (f *fakeRepo) MarkStarted(context.Context, int64, string, int64) error { panic("not implemented") }
func (f *fakeRepo) MarkUnsupported(context.Context, int64, string, int64) error {
	panic("not implemented")
}
func (f *fakeRepo) SetEnabled(context.Context, int64, bool, int64) error { panic("not implemented") }
func (f *fakeRepo) Reschedule(context.Context, int64, int64, int64) error { panic("not implemented") }
func (f *fakeRepo) UpdateDefinition(context.Context, int64, domain.TaskUpdate) error {
	panic("not implemented")
}
func (f *fakeRepo) CompleteTask(context.Context, int64, statuses.StatusID, *string, int64) error {
	panic("not implemented")
}
func (f *fakeRepo) ReleaseClaimToPending(context.Context, int64, int64) error {
	panic("not implemented")
}
func (f *fakeRepo) DeleteTask(context.Context, int64) error                    { panic("not implemented") }
func (f *fakeRepo) UnlockStaleTasks(context.Context, int64) (int64, error)     { panic("not implemented") }
func (f *fakeRepo) ClaimTask(context.Context, int64, string, int64) (bool, error) {
	panic("not implemented")
}
func (f *fakeRepo) ReleaseClaim(context.Context, int64, string, int64) error {
	panic("not implemented")
}
func (f *fakeRepo) InsertTaskRun(context.Context, domain.TaskRun) error { panic("not implemented") }
func (f *fakeRepo) ListTaskRuns(context.Context, domain.TaskRunListFilter) (domain.TaskRunListResult, error) {
	panic("not implemented")
}

type fakeValidator struct{}

func (fakeValidator) ValidateConfig(string, *string) error { return nil }

func newService(repo *fakeRepo) *service.TasksService {
	return service.NewTasksService(repo, schedule.NewTaskQueue(), fakeValidator{})
}

func strPtr(s string) *string { return &s }

func existingTask() domain.Task {
	return domain.Task{
		ID:          7,
		Name:        "echo-job",
		Enabled:     true,
		Type:        "shell",
		Config:      strPtr(`{"command": "echo", "args": ["hi"]}`),
		IntervalSec: 30,
		StatusID:    statuses.StatusPending,
	}
}

// requestedFrom описывает тело повторного POST /tasks.
func requestedTask() domain.Task {
	return domain.NewTaskUninitialized(
		"echo-job",
		"shell",
		strPtr(`{"command": "echo", "args": ["hi"]}`),
		30,
		true,
	)
}

func TestCreateTaskInsertsNew(t *testing.T) {
	svc := newService(&fakeRepo{})

	_, created, err := svc.CreateTask(context.Background(), requestedTask())
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("created = false, want true")
	}
}

func TestCreateTaskIdenticalDefinitionReturnsExisting(t *testing.T) {
	existing := existingTask()
	svc := newService(&fakeRepo{existing: &existing})

	got, created, err := svc.CreateTask(context.Background(), requestedTask())
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("created = true, want false for identical re-POST")
	}
	if got.ID != 7 {
		t.Fatalf("id = %d, want existing task 7", got.ID)
	}
}

// Порядок ключей и пробелы в config значения не имеют: это та же задача.
func TestCreateTaskConfigKeyOrderIsIrrelevant(t *testing.T) {
	existing := existingTask()
	svc := newService(&fakeRepo{existing: &existing})

	req := requestedTask()
	req.Config = strPtr(`{ "args": ["hi"],   "command": "echo" }`)

	_, created, err := svc.CreateTask(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("created = true, want false: config differs only in formatting")
	}
}

func TestCreateTaskDifferentDefinitionConflicts(t *testing.T) {
	cases := map[string]func(*domain.Task){
		"different config value": func(task *domain.Task) {
			task.Config = strPtr(`{"command": "echo", "args": ["bye"]}`)
		},
		"different type": func(task *domain.Task) {
			task.Type = "http"
		},
		"different interval": func(task *domain.Task) {
			task.IntervalSec = 60
		},
		"different enabled": func(task *domain.Task) {
			task.Enabled = false
		},
		"config missing": func(task *domain.Task) {
			task.Config = nil
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			existing := existingTask()
			svc := newService(&fakeRepo{existing: &existing})

			req := requestedTask()
			mutate(&req)

			_, _, err := svc.CreateTask(context.Background(), req)
			if !errors.Is(err, apperr.ErrConflict) {
				t.Fatalf("err = %v, want conflict", err)
			}
		})
	}
}

// "1" и "1.0" — одно и то же JSON-число.
func TestCreateTaskConfigNumericEquivalence(t *testing.T) {
	existing := existingTask()
	existing.Config = strPtr(`{"command": "echo", "timeout_seconds": 1}`)
	svc := newService(&fakeRepo{existing: &existing})

	req := requestedTask()
	req.Config = strPtr(`{"command": "echo", "timeout_seconds": 1.0}`)

	_, created, err := svc.CreateTask(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("created = true, want false: 1 and 1.0 are the same JSON number")
	}
}
