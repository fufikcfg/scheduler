package cli_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	taskcli "github.com/fufikcfg/scheduler/internal/tasks/transport/cli"
	basecli "github.com/fufikcfg/scheduler/internal/transport/cli"
)

func TestHandleArgsIgnoresOtherCommands(t *testing.T) {
	handled, err := taskcli.HandleArgs(nil)
	if handled || err != nil {
		t.Fatalf("nil args handled=%v err=%v", handled, err)
	}
	handled, err = taskcli.HandleArgs([]string{"migrate", "up"})
	if handled || err != nil {
		t.Fatalf("migrate handled=%v err=%v", handled, err)
	}
}

func TestTaskListCallsAPI(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"items":[{"id":"7","name":"echo"}],"meta":{"limit":20,"offset":0,"total":1}}}`))
	}))
	t.Cleanup(srv.Close)

	var out strings.Builder
	err := taskcli.Execute([]string{"task", "list", "--enabled=true", "--status", "failed", "--limit", "20"}, &out, &out, func() (*basecli.Client, error) {
		return basecli.NewClient(srv.URL, "secret"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotQuery, "enabled=true") || !strings.Contains(gotQuery, "status=failed") || !strings.Contains(gotQuery, "limit=20") {
		t.Fatalf("query = %q", gotQuery)
	}
	if !strings.Contains(out.String(), `"name": "echo"`) {
		t.Fatalf("output = %s", out.String())
	}
}

func TestTaskCreateSendsBody(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		gotBody = string(payload)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"status":"success","data":{"id":"3","name":"echo-job"}}`))
	}))
	t.Cleanup(srv.Close)

	err := taskcli.Execute([]string{
		"task", "create",
		"--name", "echo-job",
		"--type", "shell",
		"--interval", "30",
		"--enabled=false",
		"--config", `{"command":"echo","args":["hi"]}`,
	}, io.Discard, io.Discard, func() (*basecli.Client, error) {
		return basecli.NewClient(srv.URL, "secret"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"name":"echo-job"`, `"type":"shell"`, `"intervalSec":30`, `"enabled":false`, `"command":"echo"`} {
		if !strings.Contains(gotBody, part) {
			t.Fatalf("body %s missing %s", gotBody, part)
		}
	}
}

func TestTaskUpdateUsesPatch(t *testing.T) {
	var gotMethod string
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"id":"4","name":"echo-job","intervalSec":30}}`))
	}))
	t.Cleanup(srv.Close)

	err := taskcli.Execute([]string{"task", "update", "4", "--interval", "30"}, io.Discard, io.Discard, func() (*basecli.Client, error) {
		return basecli.NewClient(srv.URL, "secret"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPatch {
		t.Fatalf("method = %s, want PATCH", gotMethod)
	}
	if gotPath != "/api/v1/tasks/4" {
		t.Fatalf("path = %q", gotPath)
	}
}

func TestTaskUpdateRequiresAFlag(t *testing.T) {
	err := taskcli.Execute([]string{"task", "update", "4"}, io.Discard, io.Discard, func() (*basecli.Client, error) {
		t.Fatal("client should not be created")
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), "at least one") {
		t.Fatalf("err = %v", err)
	}
}
