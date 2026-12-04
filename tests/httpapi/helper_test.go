// Package httpapi_test — HTTP end-to-end тесты (REFACTORING §8, третий
// уровень): реальный HTTP-слой (роутер, middleware, хендлеры) и реальный
// сервис, но репозиторий замокан в памяти — интерфейс service.TasksRepository
// это позволяет. БД и воркеры не поднимаются.
package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/schedule"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/executor"
	"github.com/fufikcfg/scheduler/internal/tasks/service"
	taskshttp "github.com/fufikcfg/scheduler/internal/tasks/transport/http"
	"github.com/fufikcfg/scheduler/internal/transport/http/health"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"go.uber.org/zap"
)

const testAPIKey = "test-secret"

// --- mock репозитория ---

// mockRepo — in-memory реализация service.TasksRepository. Методы,
// которые HTTP-слой не вызывает (claim, due-выборка, отметки воркера),
// оставлены panic-заглушками: их вызов из HTTP-теста — ошибка сценария.
type mockRepo struct {
	mu     sync.Mutex
	seq    int64
	tasks  map[int64]domain.Task
	byName map[string]int64
	runs   map[int64][]domain.TaskRun
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		tasks:  make(map[int64]domain.Task),
		byName: make(map[string]int64),
		runs:   make(map[int64][]domain.TaskRun),
	}
}

func (m *mockRepo) CreateTask(_ context.Context, task domain.Task) (domain.Task, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.byName[task.Name]; ok {
		return m.tasks[id], false, nil
	}
	m.seq++
	task.ID = m.seq
	m.tasks[task.ID] = task
	m.byName[task.Name] = task.ID
	return task, true, nil
}

func (m *mockRepo) GetTask(_ context.Context, taskID int64) (domain.Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, ok := m.tasks[taskID]
	if !ok {
		return domain.Task{}, apperr.ErrNotFound
	}
	return task, nil
}

func (m *mockRepo) ListTasks(_ context.Context, filter domain.ListFilter) (domain.ListResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	items := make([]domain.Task, 0, len(m.tasks))
	for _, task := range m.tasks {
		if filter.Enabled != nil && task.Enabled != *filter.Enabled {
			continue
		}
		if filter.Type != nil && task.Type != *filter.Type {
			continue
		}
		if filter.StatusID != nil && task.StatusID != *filter.StatusID {
			continue
		}
		if filter.LastStatusID != nil {
			if task.LastStatusID == nil || *task.LastStatusID != *filter.LastStatusID {
				continue
			}
		}
		items = append(items, task)
	}
	// Тот же порядок, что у реального репозитория: next_run_at, id.
	sort.Slice(items, func(i, j int) bool {
		if items[i].NextRunAt != items[j].NextRunAt {
			return items[i].NextRunAt < items[j].NextRunAt
		}
		return items[i].ID < items[j].ID
	})

	result := domain.ListResult{Total: int64(len(items)), Items: make([]domain.Task, 0)}
	if filter.Offset > len(items) {
		return result, nil
	}
	items = items[min(filter.Offset, len(items)):]
	if filter.Limit > 0 && filter.Limit < len(items) {
		items = items[:filter.Limit]
	}
	result.Items = append(result.Items, items...)
	return result, nil
}

func (m *mockRepo) SetEnabled(_ context.Context, taskID int64, enabled bool, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, ok := m.tasks[taskID]
	if !ok {
		return apperr.ErrNotFound
	}
	task.Enabled = enabled
	if enabled {
		task.StatusID = statuses.StatusPending
	} else {
		task.StatusID = statuses.StatusDisabled
		task.LockedBy = nil
		task.LockedAt = nil
	}
	task.UpdatedAt = now
	m.tasks[taskID] = task
	return nil
}

func (m *mockRepo) Reschedule(_ context.Context, taskID int64, nextRunAt, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, ok := m.tasks[taskID]
	if !ok {
		return apperr.ErrNotFound
	}
	task.NextRunAt = nextRunAt
	task.StatusID = statuses.StatusPending
	task.UpdatedAt = now
	m.tasks[taskID] = task
	return nil
}

func (m *mockRepo) UpdateDefinition(_ context.Context, taskID int64, update domain.TaskUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, ok := m.tasks[taskID]
	if !ok {
		return apperr.ErrNotFound
	}
	if otherID, taken := m.byName[update.Name]; taken && otherID != taskID {
		return apperr.ErrConflict
	}
	delete(m.byName, task.Name)
	task.Name = update.Name
	task.Type = update.Type
	task.Config = update.Config
	task.IntervalSec = update.IntervalSec
	task.Enabled = update.Enabled
	task.StatusID = update.StatusID
	if update.NextRunAt != nil {
		task.NextRunAt = *update.NextRunAt
	}
	task.UpdatedAt = update.UpdatedAt
	m.tasks[taskID] = task
	m.byName[task.Name] = taskID
	return nil
}

func (m *mockRepo) DeleteTask(_ context.Context, taskID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, ok := m.tasks[taskID]
	if !ok {
		return apperr.ErrNotFound
	}
	delete(m.tasks, taskID)
	delete(m.byName, task.Name)
	delete(m.runs, taskID)
	return nil
}

func (m *mockRepo) ListTaskRuns(_ context.Context, filter domain.TaskRunListFilter) (domain.TaskRunListResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	runs := m.runs[filter.TaskID]
	result := domain.TaskRunListResult{Total: int64(len(runs)), Items: make([]domain.TaskRun, 0)}
	if filter.Offset > len(runs) {
		return result, nil
	}
	runs = runs[min(filter.Offset, len(runs)):]
	if filter.Limit > 0 && filter.Limit < len(runs) {
		runs = runs[:filter.Limit]
	}
	result.Items = append(result.Items, runs...)
	return result, nil
}

// seedRuns добавляет историю запусков напрямую в мок.
func (m *mockRepo) seedRuns(taskID int64, runs ...domain.TaskRun) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.runs[taskID] = runs
}

func (m *mockRepo) GetTasksDueWithin(context.Context, time.Duration) ([]domain.Task, error) {
	panic("not implemented")
}
func (m *mockRepo) MarkStarted(context.Context, int64, string, int64) error {
	panic("not implemented")
}
func (m *mockRepo) MarkUnsupported(context.Context, int64, string, int64) error {
	panic("not implemented")
}
func (m *mockRepo) CompleteTask(context.Context, int64, statuses.StatusID, *string, int64) error {
	panic("not implemented")
}
func (m *mockRepo) ReleaseClaimToPending(context.Context, int64, int64) error {
	panic("not implemented")
}
func (m *mockRepo) UnlockStaleTasks(context.Context, int64) (int64, error) {
	panic("not implemented")
}
func (m *mockRepo) ClaimTask(context.Context, int64, string, int64) (bool, error) {
	panic("not implemented")
}
func (m *mockRepo) ReleaseClaim(context.Context, int64, string, int64) error {
	panic("not implemented")
}
func (m *mockRepo) InsertTaskRun(context.Context, domain.TaskRun) error {
	panic("not implemented")
}

// --- сборка сервера ---

type pingerFunc func(ctx context.Context) error

func (f pingerFunc) Ping(ctx context.Context) error { return f(ctx) }

// newTestServer собирает HTTP-слой так же, как wire.go: реальные роутер,
// middleware (включая Auth), хендлеры tasks и health, реальный сервис —
// но с mockRepo вместо Postgres. maxLimit — APP_API_MAX_LIMIT.
func newTestServer(t *testing.T, repo *mockRepo, maxLimit int, readyErr error) *httptest.Server {
	t.Helper()

	nopLog := &logger.Logger{Logger: zap.NewNop()}

	registry := executor.NewRegistry()
	registry.Register("http", executor.NewHTTPExecutor())

	svc := service.NewTasksService(repo, schedule.NewTaskQueue(), registry)
	handler := taskshttp.NewTasksHandler(svc, server.NewAPIConfig(maxLimit), []string{"http"})

	srv := server.NewServer(
		config.ServerConfig{Addr: "127.0.0.1:0", ShutdownTimeout: time.Second},
		nopLog,
		middleware.AuthConfig{APIKey: testAPIKey, AllowIPs: []string{"127.0.0.1"}},
	)
	srv.Router().RegisterRoutes(health.NewHandler(pingerFunc(func(context.Context) error {
		return readyErr
	}), nopLog).Routes())
	srv.Router().RegisterRoutes(handler.Routes())

	httpSrv := httptest.NewServer(srv.Router())
	t.Cleanup(httpSrv.Close)
	return httpSrv
}

// --- helpers запросов/ответов ---

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
}

type errorData struct {
	Message     string `json:"message"`
	Code        int    `json:"code"`
	Description string `json:"description"`
	Fields      []struct {
		Name    string `json:"name"`
		Message string `json:"message"`
	} `json:"fields"`
}

// do выполняет запрос; пустой token — запрос без X-PRIVATE-TOKEN.
func do(t *testing.T, method, url, contentType, body, token string) *http.Response {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set(middleware.PrivateTokenHeader, token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// auth — запрос с валидным токеном.
func auth(t *testing.T, method, url, body string) *http.Response {
	t.Helper()
	return do(t, method, url, "application/json", body, testAPIKey)
}

func decodeEnvelope(t *testing.T, resp *http.Response) envelope {
	t.Helper()
	var env envelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatalf("decode envelope (status %d): %v", resp.StatusCode, err)
	}
	return env
}

// fieldNames — имена полей из data.fields ошибки валидации.
func fieldNames(t *testing.T, env envelope) []string {
	t.Helper()
	var data errorData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode error data: %v", err)
	}
	names := make([]string, 0, len(data.Fields))
	for _, f := range data.Fields {
		names = append(names, f.Name)
	}
	return names
}

// createTask создает http-задачу через API и возвращает её id.
func createTask(t *testing.T, srv *httptest.Server, name string) int64 {
	t.Helper()
	body := `{"name":"` + name + `","type":"http","config":{"url":"https://example.com/hook"},"intervalSec":60}`
	resp := auth(t, http.MethodPost, srv.URL+"/api/v1/tasks", body)
	if resp.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("create %q: status = %d, body = %s", name, resp.StatusCode, raw)
	}
	env := decodeEnvelope(t, resp)
	var task struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(env.Data, &task); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	return task.ID
}

var errReady = errors.New("db is down")
