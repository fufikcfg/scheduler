package integration

import (
	"context"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/statuses"
)

// TestCreateClaimFinishShiftsNextRunAt — сквозной сценарий репозитория:
// create → claim → finished. Для периодической задачи next_run_at считается
// от момента завершения (now + interval_sec), а не от старого расписания (§2.3).
func TestCreateClaimFinishShiftsNextRunAt(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().Unix()

	// Задача уже просрочена: её старое next_run_at в прошлом.
	task := newTask("shift-me", 60)
	task.NextRunAt = now - 30
	created := createTask(t, repo, task)

	claimed, err := repo.ClaimTask(ctx, created.ID, "worker-1", now)
	if err != nil || !claimed {
		t.Fatalf("claim: claimed = %v, err = %v", claimed, err)
	}

	finishedAt := now + 2
	if err := repo.CompleteTask(ctx, created.ID, statuses.StatusSuccess, nil, finishedAt); err != nil {
		t.Fatalf("complete: %v", err)
	}

	finished := getTask(t, repo, created.ID)
	if finished.NextRunAt != finishedAt+60 {
		t.Fatalf("next_run_at = %d, want %d (finished_at + interval)", finished.NextRunAt, finishedAt+60)
	}
	if finished.NextRunAt <= created.NextRunAt {
		t.Fatalf("next_run_at = %d did not move past %d", finished.NextRunAt, created.NextRunAt)
	}
	if finished.StatusID != statuses.StatusPending {
		t.Fatalf("status = %s, want PENDING (ждёт следующего запуска)", finished.StatusID)
	}
	if finished.LastStatusID == nil || *finished.LastStatusID != statuses.StatusSuccess {
		t.Fatalf("last_status_id = %v, want SUCCESS", finished.LastStatusID)
	}
}
