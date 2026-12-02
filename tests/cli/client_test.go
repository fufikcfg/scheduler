package cli_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	basecli "github.com/fufikcfg/scheduler/internal/transport/cli"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
)

func TestBaseURL(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: ":8080", want: "http://127.0.0.1:8080"},
		{in: "0.0.0.0:8080", want: "http://127.0.0.1:8080"},
		{in: "127.0.0.1:9090", want: "http://127.0.0.1:9090"},
		{in: "http://localhost:8080/ignored", want: "http://localhost:8080"},
	}
	for _, tt := range tests {
		got, err := basecli.BaseURL(tt.in)
		if err != nil {
			t.Fatalf("BaseURL(%q) error = %v", tt.in, err)
		}
		if got != tt.want {
			t.Fatalf("BaseURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}

	if _, err := basecli.BaseURL(""); err == nil {
		t.Fatal("empty address returned nil error")
	}
}

func TestClientDo(t *testing.T) {
	var gotToken, gotPath, gotMethod, gotClient string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotToken = r.Header.Get("X-PRIVATE-TOKEN")
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotClient = r.Header.Get(middleware.ClientHeader)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"status":"success","data":{"id":"12","status":"PENDING"}}`)
	}))
	t.Cleanup(srv.Close)

	data, err := basecli.NewClient(srv.URL, "secret").Do(context.Background(), http.MethodPost, "/tasks/12/run", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/tasks/12/run" || gotToken != "secret" {
		t.Fatalf("request = %s %s token %q", gotMethod, gotPath, gotToken)
	}
	if gotClient != "cli" {
		t.Fatalf("client header = %q, want %q", gotClient, "cli")
	}
	if !strings.Contains(string(data), `"id":"12"`) {
		t.Fatalf("data = %s", data)
	}
}

func TestClientAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, `{"status":"error","data":{"message":"failed run task","code":409,"description":"error conflict","fields":[]}}`)
	}))
	t.Cleanup(srv.Close)

	_, err := basecli.NewClient(srv.URL, "secret").Do(context.Background(), http.MethodPost, "/tasks/12/run", nil, nil)
	var apiErr *basecli.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v", err)
	}
	if apiErr.Code != 409 || apiErr.Message != "failed run task" {
		t.Fatalf("api error = %+v", apiErr)
	}
}
