package response_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

type fieldsTestDTO struct {
	ID     int64           `json:"id"`
	Name   string          `json:"name"`
	Status string          `json:"status"`
	Config json.RawMessage `json:"config"`
	Note   *string         `json:"note"`
	Skip   string          `json:"skip,omitempty"`
	hidden string
}

func TestSelectFieldsStruct(t *testing.T) {
	item := fieldsTestDTO{
		ID:     12,
		Name:   "echo",
		Status: "PENDING",
		Config: json.RawMessage(`{"command":"echo"}`),
		Skip:   "",
		hidden: "nope",
	}

	// Без fields — значение возвращается как есть.
	got, err := response.SelectFields(item, "")
	if err != nil {
		t.Fatal(err)
	}
	if dto, ok := got.(fieldsTestDTO); !ok || dto.Name != "echo" {
		t.Fatalf("unfiltered = %#v", got)
	}

	got, err = response.SelectFields(item, "id,name,config,note")
	if err != nil {
		t.Fatal(err)
	}
	filtered := got.(map[string]any)
	if filtered["id"] != int64(12) || filtered["name"] != "echo" {
		t.Fatalf("filtered = %#v", filtered)
	}
	if _, ok := filtered["status"]; ok {
		t.Fatalf("status leaked: %#v", filtered)
	}
	// note присутствует; в JSON ниже уйдёт как null.
	if _, ok := filtered["note"]; !ok {
		t.Fatalf("note missing: %#v", filtered)
	}

	// skip с omitempty и пустым значением отсутствует в представлении —
	// запросить его нельзя, как и при прежнем пути через Marshal.
	_, err = response.SelectFields(item, "skip")
	if !errors.As(err, new(*apperr.ValidationError)) {
		t.Fatalf("err = %v, want validation error for omitempty-absent field", err)
	}

	// Финальное кодирование даёт тот же JSON, что и прежний путь Marshal→Unmarshal.
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var encoded map[string]any
	if err := json.Unmarshal(raw, &encoded); err != nil {
		t.Fatal(err)
	}
	if encoded["id"] != float64(12) {
		t.Fatalf("encoded id = %#v", encoded["id"])
	}
	cfg, ok := encoded["config"].(map[string]any)
	if !ok || cfg["command"] != "echo" {
		t.Fatalf("encoded config = %#v", encoded["config"])
	}
	if val, ok := encoded["note"]; !ok || val != nil {
		t.Fatalf("encoded note = %#v (ok=%v)", val, ok)
	}

	// Неизвестное поле → 400, как раньше.
	_, err = response.SelectFields(item, "missing")
	var ve *apperr.ValidationError
	if !errors.As(err, &ve) || ve.Fields[0].Name != "fields" {
		t.Fatalf("err = %v, want validation error on fields", err)
	}
}

func TestSelectFieldsStructSlice(t *testing.T) {
	items := []fieldsTestDTO{
		{ID: 1, Name: "a", Status: "PENDING"},
		{ID: 2, Name: "b", Status: "DISABLED"},
	}

	got, err := response.SelectFields(items, "id,name")
	if err != nil {
		t.Fatal(err)
	}
	rows := got.([]map[string]any)
	if len(rows) != 2 || rows[0]["id"] != int64(1) || rows[1]["name"] != "b" {
		t.Fatalf("rows = %#v", rows)
	}
	if _, ok := rows[0]["status"]; ok {
		t.Fatalf("status leaked: %#v", rows[0])
	}

	_, err = response.SelectFields(items, "nope")
	if !errors.As(err, new(*apperr.ValidationError)) {
		t.Fatalf("err = %v, want validation error", err)
	}
}

func TestSelectFieldsPointerAndFallback(t *testing.T) {
	item := &fieldsTestDTO{ID: 3, Name: "ptr"}
	got, err := response.SelectFields(item, "id")
	if err != nil {
		t.Fatal(err)
	}
	if got.(map[string]any)["id"] != int64(3) {
		t.Fatalf("got = %#v", got)
	}

	// Неподдерживаемый тип — прежняя ошибка из JSON-пути.
	_, err = response.SelectFields(42, "id")
	if !errors.Is(err, apperr.ErrInvalidArgument) {
		t.Fatalf("err = %v, want invalid argument", err)
	}
}
