package response_test

import (
	"errors"
	"testing"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

func TestParseFields(t *testing.T) {
	got, err := response.ParseFields("  ")
	if err != nil || got != nil {
		t.Fatalf("empty = %#v, %v", got, err)
	}

	got, err = response.ParseFields(" id, name ")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["id"]; !ok {
		t.Fatalf("missing id in %#v", got)
	}
	if _, ok := got["name"]; !ok {
		t.Fatalf("missing name in %#v", got)
	}

	_, err = response.ParseFields("id,,name")
	var ve *apperr.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v, want validation error", err)
	}
	if len(ve.Fields) != 1 || ve.Fields[0].Name != "fields" {
		t.Fatalf("fields = %#v", ve.Fields)
	}
}

func TestSelectFields(t *testing.T) {
	item := map[string]any{"id": "1", "name": "echo", "status": "IDLE"}

	got, err := response.SelectFields(item, "")
	if err != nil {
		t.Fatal(err)
	}
	same, ok := got.(map[string]any)
	if !ok || same["name"] != "echo" || same["status"] != "IDLE" {
		t.Fatalf("unfiltered = %#v", got)
	}

	got, err = response.SelectFields(item, "id,name")
	if err != nil {
		t.Fatal(err)
	}
	filtered := got.(map[string]any)
	if filtered["id"] != "1" || filtered["name"] != "echo" {
		t.Fatalf("filtered = %#v", filtered)
	}
	if _, ok := filtered["status"]; ok {
		t.Fatalf("status leaked: %#v", filtered)
	}

	list := []map[string]any{item, {"id": "2", "name": "ping", "status": "FAILED"}}
	got, err = response.SelectFields(list, "name")
	if err != nil {
		t.Fatal(err)
	}
	rows := got.([]map[string]any)
	if len(rows) != 2 || rows[0]["name"] != "echo" || rows[1]["name"] != "ping" {
		t.Fatalf("rows = %#v", rows)
	}
	if _, ok := rows[0]["id"]; ok {
		t.Fatalf("id leaked: %#v", rows[0])
	}

	_, err = response.SelectFields(item, "missing")
	if !errors.As(err, new(*apperr.ValidationError)) {
		t.Fatalf("err = %v, want validation error", err)
	}
}
