package request_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/transport/http/request"
)

type payload struct {
	Name string `json:"name" validate:"required"`
}

func newRequest(contentType, body string) (*httptest.ResponseRecorder, *http.Request) {
	r := httptest.NewRequest("POST", "/api/v1/tasks", strings.NewReader(body))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	return httptest.NewRecorder(), r
}

func TestValidateContentType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		wantErr     bool
	}{
		{name: "missing content-type rejected", contentType: "", wantErr: true},
		{name: "text/plain rejected", contentType: "text/plain", wantErr: true},
		{name: "form rejected", contentType: "application/x-www-form-urlencoded", wantErr: true},
		{name: "json accepted", contentType: "application/json", wantErr: false},
		{name: "json with charset accepted", contentType: "application/json; charset=utf-8", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, r := newRequest(tt.contentType, `{"name":"x"}`)
			var dest payload
			err := request.Validate(w, r, &dest)
			if tt.wantErr {
				if !errors.Is(err, apperr.ErrUnsupportedMediaType) {
					t.Fatalf("error = %v, want ErrUnsupportedMediaType", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
		})
	}
}

func TestValidateDisallowUnknownFields(t *testing.T) {
	w, r := newRequest("application/json", `{"name":"x","nme":"typo"}`)
	var dest payload
	err := request.Validate(w, r, &dest)

	var ve *apperr.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error = %v, want ValidationError", err)
	}
	if len(ve.Fields) != 1 || !strings.Contains(ve.Fields[0].Message, "unknown field") {
		t.Fatalf("fields = %+v, want unknown field message", ve.Fields)
	}
}

func TestValidateKnownFieldsPass(t *testing.T) {
	w, r := newRequest("application/json", `{"name":"x"}`)
	var dest payload
	if err := request.Validate(w, r, &dest); err != nil {
		t.Fatalf("error = %v, want nil", err)
	}
	if dest.Name != "x" {
		t.Fatalf("name = %q, want x", dest.Name)
	}
}
