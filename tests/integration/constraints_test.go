package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/jackc/pgx/v5/pgconn"
)

// CHECK-ограничения из REFACTORING §7.3 и §7.2: инварианты, которые раньше
// держались только в коде, теперь гарантирует БД. Вставки идут в обход
// репозитория — проверяется именно схема.

const insertTaskSQL = `
	INSERT INTO tasks (
	    name, enabled, type, config, status_id,
	    interval_sec, next_run_at, created_at, updated_at,
	    locked_by, locked_at
	) VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $9, $10, $11)
`

type taskRow struct {
	name        string
	config      *string // JSON-строка; nil → NULL
	intervalSec int64
	lockedBy    *string
	lockedAt    *int64
}

func insertRaw(t *testing.T, row taskRow) error {
	t.Helper()
	_, p := newTestRepoAndPool(t)

	now := time.Now().Unix()
	_, err := p.Exec(
		context.Background(),
		insertTaskSQL,
		row.name,
		true,
		"http",
		row.config,
		statuses.StatusPending,
		row.intervalSec,
		now,
		now,
		now,
		row.lockedBy,
		row.lockedAt,
	)
	return err
}

func expectCheckViolation(t *testing.T, err error, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("err = %v, want CHECK violation (23514)", err)
	}
	if pgErr.ConstraintName != constraint {
		t.Fatalf("constraint = %q, want %q", pgErr.ConstraintName, constraint)
	}
}

func TestCheckIntervalSecNonNegative(t *testing.T) {
	err := insertRaw(t, taskRow{name: "negative-interval", intervalSec: -1})
	expectCheckViolation(t, err, "chk_tasks_interval_sec_nonneg")
}

// Полу-блокировка: locked_by без locked_at (и наоборот) не имеет смысла.
func TestCheckLockPair(t *testing.T) {
	err := insertRaw(t, taskRow{name: "half-lock-by", intervalSec: 0, lockedBy: strPtr("worker-1")})
	expectCheckViolation(t, err, "chk_tasks_lock_pair")

	now := time.Now().Unix()
	err = insertRaw(t, taskRow{name: "half-lock-at", intervalSec: 0, lockedAt: &now})
	expectCheckViolation(t, err, "chk_tasks_lock_pair")

	// Целостная блокировка проходит.
	if err := insertRaw(t, taskRow{
		name: "full-lock", intervalSec: 0, lockedBy: strPtr("worker-1"), lockedAt: &now,
	}); err != nil {
		t.Fatalf("full lock insert: %v", err)
	}
}

// config — JSONB с CHECK на объект (§7.2): NULL и объект проходят, скаляр — нет.
func TestCheckConfigObject(t *testing.T) {
	if err := insertRaw(t, taskRow{name: "null-config", intervalSec: 0}); err != nil {
		t.Fatalf("NULL config insert: %v", err)
	}
	if err := insertRaw(t, taskRow{name: "object-config", intervalSec: 0, config: strPtr(`{"url":"https://example.com"}`)}); err != nil {
		t.Fatalf("object config insert: %v", err)
	}

	err := insertRaw(t, taskRow{name: "scalar-config", intervalSec: 0, config: strPtr(`"just a string"`)})
	expectCheckViolation(t, err, "chk_tasks_config_object")

	err = insertRaw(t, taskRow{name: "array-config", intervalSec: 0, config: strPtr(`[1,2,3]`)})
	expectCheckViolation(t, err, "chk_tasks_config_object")
}
