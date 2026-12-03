package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func TestCreateTaskInsertAndConflict(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	before := time.Now().Unix()
	created, inserted, err := repo.CreateTask(ctx, newTask("nightly-report", 60))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !inserted {
		t.Fatal("inserted = false, want true")
	}
	if created.StatusID != statuses.StatusPending {
		t.Fatalf("status = %s, want PENDING", created.StatusID)
	}
	if created.NextRunAt < before+60 {
		t.Fatalf("next_run_at = %d, want >= %d (now + interval)", created.NextRunAt, before+60)
	}

	// ON CONFLICT (name) DO NOTHING: та же задача возвращается с created=false.
	again, inserted, err := repo.CreateTask(ctx, newTask("nightly-report", 60))
	if err != nil {
		t.Fatalf("re-create: %v", err)
	}
	if inserted {
		t.Fatal("inserted = true on name conflict, want false")
	}
	if again.ID != created.ID {
		t.Fatalf("conflict returned id = %d, want existing %d", again.ID, created.ID)
	}
}

func TestGetTaskAndGetTaskByName(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	created := createTask(t, repo, newTask("get-me", 30))

	byID, err := repo.GetTask(ctx, created.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if byID.Name != "get-me" {
		t.Fatalf("name = %q, want %q", byID.Name, "get-me")
	}

	byName, err := repo.GetTaskByName(ctx, "get-me")
	if err != nil {
		t.Fatalf("get by name: %v", err)
	}
	if byName.ID != created.ID {
		t.Fatalf("by-name id = %d, want %d", byName.ID, created.ID)
	}

	if _, err := repo.GetTask(ctx, 999999); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("get missing: err = %v, want ErrNotFound", err)
	}
	if _, err := repo.GetTaskByName(ctx, "no-such-task"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("get by missing name: err = %v, want ErrNotFound", err)
	}
}

func TestListTasksFiltersAndPagination(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	// Интервалы разнесены, чтобы ORDER BY next_run_at был детерминирован.
	alpha := createTask(t, repo, newTask("alpha", 60))  // enabled, PENDING
	gamma := createTask(t, repo, newTask("gamma", 0))   // one-shot, ниже станет SUCCESS+DISABLED
	beta := newTask("beta", 120)                        // disabled с самого начала
	beta.Enabled = false
	beta.StatusID = statuses.StatusDisabled
	beta = createTask(t, repo, beta)
	delta := newTask("delta", 180) // другой type
	delta.Type = "shell"
	delta = createTask(t, repo, delta)

	now := time.Now().Unix()
	if err := repo.CompleteTask(ctx, gamma.ID, statuses.StatusSuccess, nil, now); err != nil {
		t.Fatalf("complete gamma: %v", err)
	}

	t.Run("no filter returns all with total", func(t *testing.T) {
		res, err := repo.ListTasks(ctx, domain.ListFilter{})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if res.Total != 4 || len(res.Items) != 4 {
			t.Fatalf("total = %d, len = %d, want 4/4", res.Total, len(res.Items))
		}
		// COUNT(*) OVER (): порядок — next_run_at ASC: gamma(0), alpha(60), beta(120), delta(180).
		wantOrder := []int64{gamma.ID, alpha.ID, beta.ID, delta.ID}
		for i, id := range wantOrder {
			if res.Items[i].ID != id {
				t.Fatalf("items[%d].id = %d, want %d (order by next_run_at)", i, res.Items[i].ID, id)
			}
		}
	})

	t.Run("filter by enabled", func(t *testing.T) {
		enabled := false
		res, err := repo.ListTasks(ctx, domain.ListFilter{Enabled: &enabled})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		// beta создана выключенной, gamma выключилась при завершении one-shot.
		if res.Total != 2 {
			t.Fatalf("total = %d, want 2 (beta, gamma)", res.Total)
		}
	})

	t.Run("filter by status", func(t *testing.T) {
		res, err := repo.ListTasks(ctx, domain.ListFilter{StatusID: statusPtr(statuses.StatusPending)})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if res.Total != 2 {
			t.Fatalf("total = %d, want 2 (alpha, delta)", res.Total)
		}
	})

	t.Run("filter by last status", func(t *testing.T) {
		res, err := repo.ListTasks(ctx, domain.ListFilter{LastStatusID: statusPtr(statuses.StatusSuccess)})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if res.Total != 1 || res.Items[0].ID != gamma.ID {
			t.Fatalf("total = %d, want 1 (gamma)", res.Total)
		}
	})

	t.Run("filter by type", func(t *testing.T) {
		typ := "shell"
		res, err := repo.ListTasks(ctx, domain.ListFilter{Type: &typ})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if res.Total != 1 || res.Items[0].ID != delta.ID {
			t.Fatalf("total = %d, want 1 (delta)", res.Total)
		}
	})

	t.Run("pagination keeps total of the whole selection", func(t *testing.T) {
		res, err := repo.ListTasks(ctx, domain.ListFilter{Limit: 2})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if len(res.Items) != 2 || res.Total != 4 {
			t.Fatalf("len = %d, total = %d, want 2/4", len(res.Items), res.Total)
		}
		if res.Items[0].ID != gamma.ID || res.Items[1].ID != alpha.ID {
			t.Fatalf("page 1 = [%d, %d], want [gamma, alpha]", res.Items[0].ID, res.Items[1].ID)
		}

		res, err = repo.ListTasks(ctx, domain.ListFilter{Limit: 2, Offset: 2})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if len(res.Items) != 2 || res.Total != 4 {
			t.Fatalf("len = %d, total = %d, want 2/4", len(res.Items), res.Total)
		}
		if res.Items[0].ID != beta.ID || res.Items[1].ID != delta.ID {
			t.Fatalf("page 2 = [%d, %d], want [beta, delta]", res.Items[0].ID, res.Items[1].ID)
		}
	})
}

func TestGetTasksDueWithin(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	due := newTask("due-now", 60)
	due.NextRunAt = now - 10 // просрочена
	due = createTask(t, repo, due)

	future := createTask(t, repo, newTask("due-later", 7200)) // за пределами горизонта time.Hour

	locked := newTask("due-but-locked", 60)
	locked.NextRunAt = now - 10
	locked = createTask(t, repo, locked)
	claimed, err := repo.ClaimTask(ctx, locked.ID, "worker-1", now)
	if err != nil || !claimed {
		t.Fatalf("claim locked: claimed = %v, err = %v", claimed, err)
	}

	tasks, err := repo.GetTasksDueWithin(ctx, time.Hour)
	if err != nil {
		t.Fatalf("due within: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != due.ID {
		ids := make([]int64, 0, len(tasks))
		for _, task := range tasks {
			ids = append(ids, task.ID)
		}
		t.Fatalf("due ids = %v, want [%d] only (future %d and locked %d excluded)", ids, due.ID, future.ID, locked.ID)
	}
}

func TestUpdateDefinition(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	created := createTask(t, repo, newTask("old-name", 60))
	other := createTask(t, repo, newTask("other-name", 60))

	now := time.Now().Unix()
	err := repo.UpdateDefinition(ctx, created.ID, domain.TaskUpdate{
		Name:        "new-name",
		Type:        "shell",
		Config:      strPtr(`{"command":"echo"}`),
		IntervalSec: 120,
		Enabled:     false,
		StatusID:    statuses.StatusDisabled,
		NextRunAt:   nil, // не трогать колонку
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatalf("update definition: %v", err)
	}

	updated := getTask(t, repo, created.ID)
	if updated.Name != "new-name" || updated.Type != "shell" || updated.IntervalSec != 120 {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.Enabled || updated.StatusID != statuses.StatusDisabled {
		t.Fatalf("enabled = %v, status = %s, want false/DISABLED", updated.Enabled, updated.StatusID)
	}
	if updated.NextRunAt != created.NextRunAt {
		t.Fatalf("next_run_at = %d, want untouched %d (NextRunAt == nil)", updated.NextRunAt, created.NextRunAt)
	}
	if updated.Config == nil || *updated.Config == "" {
		t.Fatal("config lost after update")
	}

	// Переименование в занятое имя — unique violation → ErrConflict.
	err = repo.UpdateDefinition(ctx, created.ID, domain.TaskUpdate{
		Name:        other.Name,
		Type:        "shell",
		Config:      nil,
		IntervalSec: 120,
		Enabled:     false,
		StatusID:    statuses.StatusDisabled,
		UpdatedAt:   now,
	})
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("rename to taken name: err = %v, want ErrConflict", err)
	}

	err = repo.UpdateDefinition(ctx, 999999, domain.TaskUpdate{Name: "x", UpdatedAt: now})
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("update missing: err = %v, want ErrNotFound", err)
	}
}

func TestSetEnabled(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	created := createTask(t, repo, newTask("toggle-me", 60))

	if err := repo.SetEnabled(ctx, created.ID, false, now); err != nil {
		t.Fatalf("disable: %v", err)
	}
	task := getTask(t, repo, created.ID)
	if task.Enabled || task.StatusID != statuses.StatusDisabled {
		t.Fatalf("enabled = %v, status = %s, want false/DISABLED", task.Enabled, task.StatusID)
	}

	if err := repo.SetEnabled(ctx, created.ID, true, now); err != nil {
		t.Fatalf("enable: %v", err)
	}
	task = getTask(t, repo, created.ID)
	if !task.Enabled || task.StatusID != statuses.StatusPending {
		t.Fatalf("enabled = %v, status = %s, want true/PENDING", task.Enabled, task.StatusID)
	}

	if err := repo.SetEnabled(ctx, 999999, true, now); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("toggle missing: err = %v, want ErrNotFound", err)
	}
}

func TestClaimAndReleaseClaim(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	created := createTask(t, repo, newTask("claim-me", 60))

	claimed, err := repo.ClaimTask(ctx, created.ID, "worker-1", now)
	if err != nil || !claimed {
		t.Fatalf("first claim: claimed = %v, err = %v", claimed, err)
	}
	task := getTask(t, repo, created.ID)
	if task.StatusID != statuses.StatusRunning || task.LockedBy == nil || *task.LockedBy != "worker-1" {
		t.Fatalf("after claim: status = %s, locked_by = %v", task.StatusID, task.LockedBy)
	}

	// Повторный claim той же задачи — гонка воркеров — не должен пройти.
	claimed, err = repo.ClaimTask(ctx, created.ID, "worker-2", now)
	if err != nil {
		t.Fatalf("second claim: %v", err)
	}
	if claimed {
		t.Fatal("second claim succeeded, want false")
	}

	if err := repo.ReleaseClaim(ctx, created.ID, "worker-1", now); err != nil {
		t.Fatalf("release claim: %v", err)
	}
	task = getTask(t, repo, created.ID)
	if task.StatusID != statuses.StatusPending || task.LockedBy != nil || task.LockedAt != nil {
		t.Fatalf("after release: status = %s, locked_by = %v", task.StatusID, task.LockedBy)
	}

	// Выключенную задачу захватить нельзя.
	if err := repo.SetEnabled(ctx, created.ID, false, now); err != nil {
		t.Fatalf("disable: %v", err)
	}
	claimed, err = repo.ClaimTask(ctx, created.ID, "worker-1", now)
	if err != nil {
		t.Fatalf("claim disabled: %v", err)
	}
	if claimed {
		t.Fatal("claim of disabled task succeeded, want false")
	}
}

func TestReleaseClaimToPending(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	created := createTask(t, repo, newTask("interrupt-me", 60))
	claimed, err := repo.ClaimTask(ctx, created.ID, "worker-1", now)
	if err != nil || !claimed {
		t.Fatalf("claim: claimed = %v, err = %v", claimed, err)
	}

	// Прерванная задача (shutdown) возвращается в PENDING с next_run_at = now.
	later := now + 5
	if err := repo.ReleaseClaimToPending(ctx, created.ID, later); err != nil {
		t.Fatalf("release to pending: %v", err)
	}
	task := getTask(t, repo, created.ID)
	if task.StatusID != statuses.StatusPending {
		t.Fatalf("status = %s, want PENDING", task.StatusID)
	}
	if task.LockedBy != nil || task.LockedAt != nil {
		t.Fatalf("lock not cleared: locked_by = %v", task.LockedBy)
	}
	if task.NextRunAt != later {
		t.Fatalf("next_run_at = %d, want %d", task.NextRunAt, later)
	}
}

func TestCompleteTaskPeriodic(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	created := createTask(t, repo, newTask("periodic", 60))
	now := time.Now().Unix()
	claimed, err := repo.ClaimTask(ctx, created.ID, "worker-1", now)
	if err != nil || !claimed {
		t.Fatalf("claim: claimed = %v, err = %v", claimed, err)
	}

	finishedAt := now + 3
	if err := repo.CompleteTask(ctx, created.ID, statuses.StatusSuccess, nil, finishedAt); err != nil {
		t.Fatalf("complete: %v", err)
	}

	task := getTask(t, repo, created.ID)
	if !task.Enabled {
		t.Fatal("periodic task lost enabled after completion")
	}
	if task.StatusID != statuses.StatusPending {
		t.Fatalf("status = %s, want PENDING (periodic re-queued)", task.StatusID)
	}
	if task.LastStatusID == nil || *task.LastStatusID != statuses.StatusSuccess {
		t.Fatalf("last_status_id = %v, want SUCCESS", task.LastStatusID)
	}
	if task.LastRunAt == nil || *task.LastRunAt != finishedAt {
		t.Fatalf("last_run_at = %v, want %d", task.LastRunAt, finishedAt)
	}
	// next_run_at считается в SQL от момента завершения, а не от старого расписания.
	if task.NextRunAt != finishedAt+60 {
		t.Fatalf("next_run_at = %d, want %d (finished_at + interval)", task.NextRunAt, finishedAt+60)
	}
	if task.LockedBy != nil || task.LockedAt != nil {
		t.Fatal("lock not cleared after completion")
	}
}

func TestCompleteTaskOneShotDisables(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	created := createTask(t, repo, newTask("one-shot", 0))
	now := time.Now().Unix()

	errMsg := "boom"
	if err := repo.CompleteTask(ctx, created.ID, statuses.StatusFailed, &errMsg, now); err != nil {
		t.Fatalf("complete: %v", err)
	}

	task := getTask(t, repo, created.ID)
	// Инвариант §2.3: enabled=false ⇔ status=DISABLED; исход — в last_status_id.
	if task.Enabled {
		t.Fatal("one-shot task stayed enabled after completion")
	}
	if task.StatusID != statuses.StatusDisabled {
		t.Fatalf("status = %s, want DISABLED", task.StatusID)
	}
	if task.LastStatusID == nil || *task.LastStatusID != statuses.StatusFailed {
		t.Fatalf("last_status_id = %v, want FAILED", task.LastStatusID)
	}
	if task.LastError == nil || *task.LastError != "boom" {
		t.Fatalf("last_error = %v, want %q", task.LastError, "boom")
	}
	if task.NextRunAt != created.NextRunAt {
		t.Fatalf("next_run_at = %d, want untouched %d for one-shot", task.NextRunAt, created.NextRunAt)
	}

	if err := repo.CompleteTask(ctx, 999999, statuses.StatusSuccess, nil, now); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("complete missing: err = %v, want ErrNotFound", err)
	}
}

func TestMarkStartedAndUnsupported(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	created := createTask(t, repo, newTask("mark-me", 60))

	if err := repo.MarkStarted(ctx, created.ID, "worker-7", now); err != nil {
		t.Fatalf("mark started: %v", err)
	}
	task := getTask(t, repo, created.ID)
	if task.StatusID != statuses.StatusRunning {
		t.Fatalf("status = %s, want RUNNING", task.StatusID)
	}
	if task.LockedBy == nil || *task.LockedBy != "worker-7" || task.LockedAt == nil || *task.LockedAt != now {
		t.Fatalf("lock = (%v, %v), want (worker-7, %d)", task.LockedBy, task.LockedAt, now)
	}

	// Задача с неизвестным типом выключается навсегда, лок снимается.
	if err := repo.MarkUnsupported(ctx, created.ID, "handler not found", now); err != nil {
		t.Fatalf("mark unsupported: %v", err)
	}
	task = getTask(t, repo, created.ID)
	if task.Enabled || task.StatusID != statuses.StatusDisabled {
		t.Fatalf("enabled = %v, status = %s, want false/DISABLED", task.Enabled, task.StatusID)
	}
	if task.LastError == nil || *task.LastError != "handler not found" {
		t.Fatalf("last_error = %v", task.LastError)
	}
	if task.LockedBy != nil || task.LockedAt != nil {
		t.Fatal("lock not cleared by MarkUnsupported")
	}

	if err := repo.MarkStarted(ctx, 999999, "worker-7", now); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("mark missing: err = %v, want ErrNotFound", err)
	}
}

func TestUnlockStaleTasks(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	// «Протухший» лок: воркер умер час назад.
	stale := createTask(t, repo, newTask("stale-lock", 60))
	claimed, err := repo.ClaimTask(ctx, stale.ID, "dead-worker", now-3600)
	if err != nil || !claimed {
		t.Fatalf("claim stale: claimed = %v, err = %v", claimed, err)
	}

	// Свежий лок трогать нельзя.
	fresh := createTask(t, repo, newTask("fresh-lock", 60))
	claimed, err = repo.ClaimTask(ctx, fresh.ID, "live-worker", now)
	if err != nil || !claimed {
		t.Fatalf("claim fresh: claimed = %v, err = %v", claimed, err)
	}

	affected, err := repo.UnlockStaleTasks(ctx, now-60)
	if err != nil {
		t.Fatalf("unlock stale: %v", err)
	}
	if affected != 1 {
		t.Fatalf("affected = %d, want 1", affected)
	}

	task := getTask(t, repo, stale.ID)
	if task.StatusID != statuses.StatusPending || task.LockedBy != nil || task.LockedAt != nil {
		t.Fatalf("stale task: status = %s, locked_by = %v, want PENDING and unlocked", task.StatusID, task.LockedBy)
	}

	task = getTask(t, repo, fresh.ID)
	if task.StatusID != statuses.StatusRunning || task.LockedBy == nil {
		t.Fatalf("fresh task: status = %s, locked_by = %v, want RUNNING and locked", task.StatusID, task.LockedBy)
	}
}

func TestDeleteTask(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	created := createTask(t, repo, newTask("delete-me", 60))

	if err := repo.DeleteTask(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.GetTask(ctx, created.ID); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("get deleted: err = %v, want ErrNotFound", err)
	}
	if err := repo.DeleteTask(ctx, created.ID); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("re-delete: err = %v, want ErrNotFound", err)
	}
}

func TestTaskRuns(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	created := createTask(t, repo, newTask("with-runs", 60))

	runs := []domain.TaskRun{
		{TaskID: created.ID, StartedAt: &now, FinishedAt: now + 1, Status: domain.RunStatusSuccess, OutputHead: strPtr("ok")},
		{TaskID: created.ID, StartedAt: &now, FinishedAt: now + 2, Status: domain.RunStatusFailed, Error: strPtr("boom")},
		{TaskID: created.ID, FinishedAt: now + 3, Status: domain.RunStatusInterrupted},
	}
	for _, run := range runs {
		if err := repo.InsertTaskRun(ctx, run); err != nil {
			t.Fatalf("insert run: %v", err)
		}
	}

	res, err := repo.ListTaskRuns(ctx, domain.TaskRunListFilter{TaskID: created.ID})
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	if res.Total != 3 || len(res.Items) != 3 {
		t.Fatalf("total = %d, len = %d, want 3/3", res.Total, len(res.Items))
	}
	// Свежие первыми (ORDER BY id DESC).
	if res.Items[0].Status != domain.RunStatusInterrupted || res.Items[2].Status != domain.RunStatusSuccess {
		t.Fatalf("order = [%s, %s, %s], want [INTERRUPTED, FAILED, SUCCESS]",
			res.Items[0].Status, res.Items[1].Status, res.Items[2].Status)
	}
	if res.Items[0].StartedAt != nil {
		t.Fatalf("interrupted run started_at = %v, want NULL", *res.Items[0].StartedAt)
	}

	// Пагинация: total — по всей истории, как в ListTasks.
	res, err = repo.ListTaskRuns(ctx, domain.TaskRunListFilter{TaskID: created.ID, Limit: 2})
	if err != nil {
		t.Fatalf("list runs page 1: %v", err)
	}
	if len(res.Items) != 2 || res.Total != 3 {
		t.Fatalf("len = %d, total = %d, want 2/3", len(res.Items), res.Total)
	}
	res, err = repo.ListTaskRuns(ctx, domain.TaskRunListFilter{TaskID: created.ID, Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("list runs page 2: %v", err)
	}
	if len(res.Items) != 1 || res.Total != 3 {
		t.Fatalf("len = %d, total = %d, want 1/3", len(res.Items), res.Total)
	}

	// ON DELETE CASCADE: история уходит вместе с задачей.
	if err := repo.DeleteTask(ctx, created.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	res, err = repo.ListTaskRuns(ctx, domain.TaskRunListFilter{TaskID: created.ID})
	if err != nil {
		t.Fatalf("list runs after delete: %v", err)
	}
	if res.Total != 0 || len(res.Items) != 0 {
		t.Fatalf("after delete: total = %d, want 0 (cascade)", res.Total)
	}
}
