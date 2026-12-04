// Package integration — интеграционные тесты репозитория поверх живого
// PostgreSQL (REFACTORING §8, второй уровень).
//
// Тесты читают DSN из DATABASE_URL; без него честно скипаются.
// База обязана быть throwaway: миграции накатываются из migrations.SchemaFS,
// а таблицы очищаются (TRUNCATE) перед каждым тестом. Указывать сюда
// dev-базу нельзя — схема и данные будут перезаписаны.
package integration

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/migrations"
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/repository/pg"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const databaseURLEnv = "DATABASE_URL"

// testOpTimeout — таймаут операций пула в тестах; повисший запрос
// не должен блокировать прогон.
const testOpTimeout = 10 * time.Second

// newTestRepoAndPool — репозиторий и пул поверх мигрированной и очищенной БД.
// Без DATABASE_URL тест скипается.
func newTestRepoAndPool(t *testing.T) (*pg.TasksRepository, pool.Pool) {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv(databaseURLEnv))
	if dsn == "" {
		t.Skipf("%s is not set: skipping PostgreSQL integration test", databaseURLEnv)
	}

	ctx := context.Background()
	applyMigrations(t, ctx, dsn)

	p, err := pool.NewConnectionPool(ctx, dbConfigFromURL(t, dsn))
	if err != nil {
		t.Fatalf("connect pool: %v", err)
	}
	t.Cleanup(p.Close)

	truncateAll(t, ctx, p)
	return pg.NewTasksRepository(p), p
}

func newTestRepository(t *testing.T) *pg.TasksRepository {
	t.Helper()
	repo, _ := newTestRepoAndPool(t)
	return repo
}

// applyMigrations накатывает схему из migrations.SchemaFS встроенным goose.
// Это тот же набор миграций, что применяет `scheduler migrate up`
// (internal/transport/cli); здесь — goose.Provider вместо глобального
// SetBaseFS, чтобы хелпер не трогал глобальное состояние goose.
func applyMigrations(t *testing.T, ctx context.Context, dsn string) {
	t.Helper()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = db.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.SchemaFS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
}

// dbConfigFromURL разбирает postgres:// DSN в config.DBConfig, чтобы пул
// создавался тем же кодом, что и в проде (pool.NewConnectionPool).
func dbConfigFromURL(t *testing.T, dsn string) config.DBConfig {
	t.Helper()

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse %s: %v", databaseURLEnv, err)
	}
	password, _ := u.User.Password()
	port := u.Port()
	if port == "" {
		port = "5432"
	}
	sslmode := u.Query().Get("sslmode")
	if sslmode == "" {
		sslmode = "disable"
	}

	return config.DBConfig{
		Host:     u.Hostname(),
		Port:     port,
		User:     u.User.Username(),
		Password: password,
		Database: strings.TrimPrefix(u.Path, "/"),
		SSLMode:  sslmode,
		Timeout:  testOpTimeout,
	}
}

// truncateAll очищает таблицы между тестами: схема общая, данные — нет.
func truncateAll(t *testing.T, ctx context.Context, p pool.Pool) {
	t.Helper()
	if _, err := p.Exec(ctx, `TRUNCATE task_runs, tasks`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

// newTask — минимальная валидная enabled-задача; CreateTask сам заполнит
// CreatedAt/UpdatedAt/NextRunAt и StatusID=PENDING.
func newTask(name string, intervalSec int64) domain.Task {
	cfg := `{"url":"https://example.com/hook"}`
	return domain.Task{
		Name:        name,
		Enabled:     true,
		Type:        "http",
		Config:      &cfg,
		IntervalSec: intervalSec,
	}
}

// createTask — newTask + CreateTask с базовыми проверками вставки.
func createTask(t *testing.T, repo *pg.TasksRepository, task domain.Task) domain.Task {
	t.Helper()

	created, inserted, err := repo.CreateTask(context.Background(), task)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if !inserted {
		t.Fatalf("task %q: inserted = false, want true", task.Name)
	}
	if created.ID <= 0 {
		t.Fatalf("task %q: id = %d, want > 0", task.Name, created.ID)
	}
	return created
}

func getTask(t *testing.T, repo *pg.TasksRepository, id int64) domain.Task {
	t.Helper()
	task, err := repo.GetTask(context.Background(), id)
	if err != nil {
		t.Fatalf("get task %d: %v", id, err)
	}
	return task
}

func strPtr(s string) *string { return &s }

func statusPtr(s statuses.StatusID) *statuses.StatusID { return &s }
