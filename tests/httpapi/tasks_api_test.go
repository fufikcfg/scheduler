package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

const tasksPath = "/api/v1/tasks"

func TestCreateTask(t *testing.T) {
	srv := newTestServer(t, newMockRepo(), 100, nil)
	body := `{"name":"nightly-report","type":"http","config":{"url":"https://example.com/hook"},"intervalSec":3600}`

	resp := auth(t, http.MethodPost, srv.URL+tasksPath, body)
	if resp.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, want 201; body = %s", resp.StatusCode, raw)
	}
	if loc := resp.Header.Get("Location"); loc != "/api/v1/tasks/1" {
		t.Fatalf("Location = %q, want /api/v1/tasks/1", loc)
	}

	env := decodeEnvelope(t, resp)
	if env.Status != "success" {
		t.Fatalf("envelope status = %q, want success", env.Status)
	}
	var task struct {
		ID          int64           `json:"id"`
		Name        string          `json:"name"`
		Status      string          `json:"status"`
		Config      json.RawMessage `json:"config"`
		IntervalSec int64           `json:"intervalSec"`
	}
	if err := json.Unmarshal(env.Data, &task); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if task.Name != "nightly-report" || task.Status != "PENDING" || task.IntervalSec != 3600 {
		t.Fatalf("task = %+v", task)
	}
	// config в ответе — объект, не строка (§2.6).
	var cfg map[string]any
	if err := json.Unmarshal(task.Config, &cfg); err != nil || cfg["url"] != "https://example.com/hook" {
		t.Fatalf("config = %s, want object with url", task.Config)
	}

	t.Run("repeat with identical body returns 200 and the same task", func(t *testing.T) {
		resp := auth(t, http.MethodPost, srv.URL+tasksPath, body)
		if resp.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("status = %d, want 200; body = %s", resp.StatusCode, raw)
		}
		env := decodeEnvelope(t, resp)
		var again struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(env.Data, &again); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if again.ID != task.ID {
			t.Fatalf("id = %d, want existing %d", again.ID, task.ID)
		}
	})

	t.Run("repeat with different body conflicts", func(t *testing.T) {
		other := `{"name":"nightly-report","type":"http","config":{"url":"https://example.com/other"},"intervalSec":3600}`
		resp := auth(t, http.MethodPost, srv.URL+tasksPath, other)
		if resp.StatusCode != http.StatusConflict {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("status = %d, want 409; body = %s", resp.StatusCode, raw)
		}
	})
}

func TestCreateTaskValidation(t *testing.T) {
	srv := newTestServer(t, newMockRepo(), 100, nil)

	t.Run("unknown type yields 400 with fields.type", func(t *testing.T) {
		resp := auth(t, http.MethodPost, srv.URL+tasksPath,
			`{"name":"some-task","type":"nope"}`)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		if names := fieldNames(t, decodeEnvelope(t, resp)); !slices.Contains(names, "type") {
			t.Fatalf("fields = %v, want to contain type", names)
		}
	})

	t.Run("invalid config yields 400 with fields.config.*", func(t *testing.T) {
		// http-конфиг без url отклоняет исполнитель с именем поля config.url.
		resp := auth(t, http.MethodPost, srv.URL+tasksPath,
			`{"name":"bad-config-task","type":"http","config":{}}`)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		if names := fieldNames(t, decodeEnvelope(t, resp)); !slices.Contains(names, "config.url") {
			t.Fatalf("fields = %v, want to contain config.url", names)
		}
	})

	t.Run("unknown JSON field yields 400", func(t *testing.T) {
		resp := auth(t, http.MethodPost, srv.URL+tasksPath,
			`{"name":"some-task","type":"http","interval_sec":5}`)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		var data errorData
		env := decodeEnvelope(t, resp)
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(data.Fields) == 0 || data.Fields[0].Name != "body" {
			t.Fatalf("fields = %+v, want body field error", data.Fields)
		}
	})

	t.Run("wrong Content-Type yields 415", func(t *testing.T) {
		resp := do(t, http.MethodPost, srv.URL+tasksPath, "text/plain",
			`{"name":"some-task","type":"http"}`, testAPIKey)
		if resp.StatusCode != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want 415", resp.StatusCode)
		}
	})

	t.Run("missing Content-Type yields 415", func(t *testing.T) {
		resp := do(t, http.MethodPost, srv.URL+tasksPath, "",
			`{"name":"some-task","type":"http"}`, testAPIKey)
		if resp.StatusCode != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want 415", resp.StatusCode)
		}
	})
}

func TestListTasks(t *testing.T) {
	srv := newTestServer(t, newMockRepo(), 50, nil)
	createTask(t, srv, "list-alpha")
	createTask(t, srv, "list-beta")

	t.Run("default pagination uses the configured ceiling", func(t *testing.T) {
		resp := auth(t, http.MethodGet, srv.URL+tasksPath, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		env := decodeEnvelope(t, resp)
		var data struct {
			Items []map[string]any `json:"items"`
			Meta  struct {
				Limit int   `json:"limit"`
				Total int64 `json:"total"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if data.Meta.Limit != 50 {
			t.Fatalf("meta.limit = %d, want default 50 (APP_API_MAX_LIMIT)", data.Meta.Limit)
		}
		if data.Meta.Total != 2 || len(data.Items) != 2 {
			t.Fatalf("total = %d, items = %d, want 2/2", data.Meta.Total, len(data.Items))
		}
	})

	t.Run("limit above the ceiling yields 400", func(t *testing.T) {
		resp := auth(t, http.MethodGet, srv.URL+tasksPath+"?limit=51", "")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		if names := fieldNames(t, decodeEnvelope(t, resp)); !slices.Contains(names, "limit") {
			t.Fatalf("fields = %v, want to contain limit", names)
		}
	})

	t.Run("explicit limit paginates", func(t *testing.T) {
		resp := auth(t, http.MethodGet, srv.URL+tasksPath+"?limit=1", "")
		env := decodeEnvelope(t, resp)
		var data struct {
			Items []map[string]any `json:"items"`
			Meta  struct {
				Total int64 `json:"total"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(data.Items) != 1 || data.Meta.Total != 2 {
			t.Fatalf("items = %d, total = %d, want 1/2", len(data.Items), data.Meta.Total)
		}
	})

	t.Run("fields filters the response", func(t *testing.T) {
		resp := auth(t, http.MethodGet, srv.URL+tasksPath+"?fields=id,name", "")
		env := decodeEnvelope(t, resp)
		var data struct {
			Items []map[string]any `json:"items"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(data.Items) == 0 {
			t.Fatal("items empty")
		}
		for key := range data.Items[0] {
			if key != "id" && key != "name" {
				t.Fatalf("unexpected key %q in filtered item %v", key, data.Items[0])
			}
		}
	})

	t.Run("unknown field yields 400", func(t *testing.T) {
		resp := auth(t, http.MethodGet, srv.URL+tasksPath+"?fields=id,nope", "")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})
}

func TestUpdateAndDeleteTask(t *testing.T) {
	srv := newTestServer(t, newMockRepo(), 100, nil)
	id := createTask(t, srv, "mutable-task")

	t.Run("PATCH partially updates", func(t *testing.T) {
		resp := auth(t, http.MethodPatch, srv.URL+tasksPath+"/1", `{"intervalSec":7200}`)
		if resp.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("status = %d, want 200; body = %s", resp.StatusCode, raw)
		}
		env := decodeEnvelope(t, resp)
		var task struct {
			Name        string `json:"name"`
			IntervalSec int64  `json:"intervalSec"`
		}
		if err := json.Unmarshal(env.Data, &task); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if task.IntervalSec != 7200 {
			t.Fatalf("intervalSec = %d, want 7200", task.IntervalSec)
		}
		if task.Name != "mutable-task" {
			t.Fatalf("name = %q, want untouched %q", task.Name, "mutable-task")
		}
	})

	t.Run("PATCH missing task yields 404", func(t *testing.T) {
		resp := auth(t, http.MethodPatch, srv.URL+tasksPath+"/999", `{"intervalSec":1}`)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})

	t.Run("PUT is not allowed", func(t *testing.T) {
		resp := auth(t, http.MethodPut, srv.URL+tasksPath+"/1", `{"intervalSec":1}`)
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want 405", resp.StatusCode)
		}
	})

	t.Run("DELETE yields 204 without body", func(t *testing.T) {
		resp := auth(t, http.MethodDelete, srv.URL+tasksPath+"/"+itoa64(id), "")
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", resp.StatusCode)
		}
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if len(raw) != 0 {
			t.Fatalf("body = %q, want empty for 204", raw)
		}

		resp = auth(t, http.MethodGet, srv.URL+tasksPath+"/1", "")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("get deleted: status = %d, want 404", resp.StatusCode)
		}
	})
}

func TestTaskActions(t *testing.T) {
	srv := newTestServer(t, newMockRepo(), 100, nil)

	t.Run("enable and disable toggle the task", func(t *testing.T) {
		// Создаём выключенную задачу.
		resp := auth(t, http.MethodPost, srv.URL+tasksPath,
			`{"name":"toggle-task","type":"http","config":{"url":"https://example.com"},"enabled":false}`)
		if resp.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("create: status = %d; body = %s", resp.StatusCode, raw)
		}

		resp = auth(t, http.MethodPost, srv.URL+tasksPath+"/1/enable", "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("enable: status = %d, want 200", resp.StatusCode)
		}
		env := decodeEnvelope(t, resp)
		var task struct {
			Enabled bool   `json:"enabled"`
			Status  string `json:"status"`
		}
		if err := json.Unmarshal(env.Data, &task); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !task.Enabled || task.Status != "PENDING" {
			t.Fatalf("after enable: enabled = %v, status = %s", task.Enabled, task.Status)
		}

		resp = auth(t, http.MethodPost, srv.URL+tasksPath+"/1/disable", "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("disable: status = %d, want 200", resp.StatusCode)
		}
		env = decodeEnvelope(t, resp)
		if err := json.Unmarshal(env.Data, &task); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if task.Enabled || task.Status != "DISABLED" {
			t.Fatalf("after disable: enabled = %v, status = %s", task.Enabled, task.Status)
		}
	})

	t.Run("run yields 202 with Location", func(t *testing.T) {
		enableTask(t, srv, 1)

		resp := auth(t, http.MethodPost, srv.URL+tasksPath+"/1/run", "")
		if resp.StatusCode != http.StatusAccepted {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("run: status = %d, want 202; body = %s", resp.StatusCode, raw)
		}
		if loc := resp.Header.Get("Location"); loc != "/api/v1/tasks/1" {
			t.Fatalf("Location = %q, want /api/v1/tasks/1", loc)
		}
	})

	t.Run("run of missing task yields 404", func(t *testing.T) {
		resp := auth(t, http.MethodPost, srv.URL+tasksPath+"/999/run", "")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})
}

// enableTask включает задачу (для сценария run, где задача должна быть enabled).
func enableTask(t *testing.T, srv *httptest.Server, id int64) *http.Response {
	t.Helper()
	resp := auth(t, http.MethodPost, srv.URL+tasksPath+"/"+itoa64(id)+"/enable", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("enable %d: status = %d", id, resp.StatusCode)
	}
	return resp
}

func TestListTaskRuns(t *testing.T) {
	repo := newMockRepo()
	srv := newTestServer(t, repo, 100, nil)
	id := createTask(t, srv, "task-with-runs")

	started := int64(1700000000)
	repo.seedRuns(id,
		domain.TaskRun{ID: 2, TaskID: id, StartedAt: &started, FinishedAt: started + 5, Status: "FAILED", Error: strPtr("boom")},
		domain.TaskRun{ID: 1, TaskID: id, StartedAt: &started, FinishedAt: started + 3, Status: "SUCCESS", OutputHead: strPtr("ok")},
	)

	t.Run("returns the run history", func(t *testing.T) {
		resp := auth(t, http.MethodGet, srv.URL+tasksPath+"/1/runs", "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		env := decodeEnvelope(t, resp)
		var data struct {
			Items []struct {
				ID     int64  `json:"id"`
				TaskID int64  `json:"taskId"`
				Status string `json:"status"`
			} `json:"items"`
			Meta struct {
				Total int64 `json:"total"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if data.Meta.Total != 2 || len(data.Items) != 2 {
			t.Fatalf("total = %d, items = %d, want 2/2", data.Meta.Total, len(data.Items))
		}
		if data.Items[0].Status != "FAILED" || data.Items[0].TaskID != id {
			t.Fatalf("items[0] = %+v, want the FAILED run of task %d", data.Items[0], id)
		}
	})

	t.Run("runs of missing task yield 404", func(t *testing.T) {
		resp := auth(t, http.MethodGet, srv.URL+tasksPath+"/999/runs", "")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})
}

func TestAuth(t *testing.T) {
	srv := newTestServer(t, newMockRepo(), 100, nil)

	t.Run("no token yields 401 on /tasks", func(t *testing.T) {
		resp := do(t, http.MethodGet, srv.URL+tasksPath, "", "", "")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
	})

	t.Run("wrong token yields 401", func(t *testing.T) {
		resp := do(t, http.MethodGet, srv.URL+tasksPath, "", "", "wrong")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
	})

	t.Run("health and ready are public", func(t *testing.T) {
		for _, path := range []string{"/api/v1/health", "/api/v1/ready"} {
			resp := do(t, http.MethodGet, srv.URL+path, "", "", "")
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s: status = %d, want 200 without token", path, resp.StatusCode)
			}
		}
	})
}

func TestReadyReportsDatabaseOutage(t *testing.T) {
	srv := newTestServer(t, newMockRepo(), 100, errReady)

	resp := do(t, http.MethodGet, srv.URL+"/api/v1/ready", "", "", "")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 when the pinger fails", resp.StatusCode)
	}

	// liveness не зависит от БД.
	resp = do(t, http.MethodGet, srv.URL+"/api/v1/health", "", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health: status = %d, want 200 even when the db is down", resp.StatusCode)
	}
}

func itoa64(n int64) string {
	return strconv.FormatInt(n, 10)
}

func strPtr(s string) *string { return &s }
