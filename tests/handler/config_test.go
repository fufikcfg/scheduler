package handler_test

import (
	"strings"
	"testing"

	"github.com/fufikcfg/scheduler/internal/tasks/handler"
)

func TestShellValidateConfig(t *testing.T) {
	h := handler.NewShellHandler(nil, nil)

	tests := []struct {
		name    string
		raw     *string
		wantErr string
	}{
		{name: "missing config", wantErr: "config is required"},
		{name: "blank", raw: ptr("  "), wantErr: "config is required"},
		{name: "not json", raw: ptr("echo"), wantErr: "not valid JSON"},
		{name: "unknown field", raw: ptr(`{"command":"echo","env":{}}`), wantErr: "not valid JSON"},
		{name: "empty command", raw: ptr(`{"command":""}`), wantErr: "command is required"},
		{name: "negative timeout", raw: ptr(`{"command":"echo","timeout_seconds":-1}`), wantErr: "timeout_seconds"},
		{name: "ok", raw: ptr(`{"command":"echo","args":["hi"],"timeout_seconds":0}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := h.ValidateConfig(tt.raw)
			assertErr(t, err, tt.wantErr)
		})
	}
}

func TestHTTPValidateConfig(t *testing.T) {
	h := handler.NewHTTPHandler(nil, nil)

	tests := []struct {
		name    string
		raw     *string
		wantErr string
	}{
		{name: "missing", wantErr: "config is required"},
		{name: "relative url", raw: ptr(`{"url":"/health"}`), wantErr: "absolute http(s) URL"},
		{name: "ftp", raw: ptr(`{"url":"ftp://example.com"}`), wantErr: "absolute http(s) URL"},
		{name: "bad method", raw: ptr(`{"url":"https://example.com","method":"FOO"}`), wantErr: "method"},
		{name: "body and command", raw: ptr(`{"url":"https://example.com","body":{"a":1},"command":"run"}`), wantErr: "mutually exclusive"},
		{name: "params number", raw: ptr(`{"url":"https://example.com","command":"run","params":1}`), wantErr: "params"},
		{name: "header crlf", raw: ptr(`{"url":"https://example.com","headers":{"X":"a\nb"}}`), wantErr: "headers"},
		{name: "bad status", raw: ptr(`{"url":"https://example.com","expected_statuses":[99]}`), wantErr: "expected_statuses"},
		{name: "null body with command", raw: ptr(`{"url":"http://example.com/hook","method":"get","body":null,"command":"ping","params":["a"]}`)},
		{name: "ok", raw: ptr(`{"url":"https://example.com/hook","method":"PUT","expected_statuses":[204]}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := h.ValidateConfig(tt.raw)
			assertErr(t, err, tt.wantErr)
		})
	}
}

func TestRegistryValidateConfig(t *testing.T) {
	reg := handler.NewHandlerRegistry()
	raw := ptr(`{"command":"echo"}`)

	err := reg.ValidateConfig("shell", raw)
	if err == nil || !strings.Contains(err.Error(), "unknown task type") {
		t.Fatalf("err = %v, want unknown task type", err)
	}

	reg.Register("shell", handler.NewShellHandler(nil, nil))
	if err := reg.ValidateConfig("shell", raw); err != nil {
		t.Fatal(err)
	}
}

func ptr(s string) *string { return &s }

func assertErr(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want substring %q", err, want)
	}
}
