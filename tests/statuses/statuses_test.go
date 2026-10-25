package statuses_test

import (
	"strings"
	"testing"

	"github.com/fufikcfg/scheduler/internal/statuses"
)

func TestStatusIDString(t *testing.T) {
	tests := []struct {
		name string
		id   statuses.StatusID
		want string
	}{
		{name: "pending", id: statuses.StatusPending, want: "PENDING"},
		{name: "running", id: statuses.StatusRunning, want: "RUNNING"},
		{name: "success", id: statuses.StatusSuccess, want: "SUCCESS"},
		{name: "failed", id: statuses.StatusFailed, want: "FAILED"},
		{name: "disabled", id: statuses.StatusDisabled, want: "DISABLED"},
		{name: "zero", id: 0, want: "unknown(0)"},
		{name: "unknown id", id: 99, want: "unknown(99)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.id.String()
			if got != tt.want {
				t.Fatalf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseStatus(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    statuses.StatusID
		wantErr bool
	}{
		{name: "pending", input: "PENDING", want: 1},
		{name: "running", input: "RUNNING", want: 2},
		{name: "success", input: "SUCCESS", want: 3},
		{name: "failed", input: "FAILED", want: 4},
		{name: "disabled", input: "DISABLED", want: 5},
		{name: "lowercase", input: "pending", wantErr: true},
		{name: "empty", input: "", wantErr: true},
		{name: "unknown name", input: "NOPE", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := statuses.ParseStatus(tt.input)
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "unknown status") {
					t.Fatalf("ParseStatus(%q) error = %v, want unknown status", tt.input, err)
				}
				if got != 0 {
					t.Fatalf("ParseStatus(%q) = %d, want 0", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseStatus(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("ParseStatus(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsValidStatus(t *testing.T) {
	tests := []struct {
		name string
		id   statuses.StatusID
		want bool
	}{
		{name: "pending", id: statuses.StatusPending, want: true},
		{name: "running", id: statuses.StatusRunning, want: true},
		{name: "success", id: statuses.StatusSuccess, want: true},
		{name: "failed", id: statuses.StatusFailed, want: true},
		{name: "disabled", id: statuses.StatusDisabled, want: true},
		{name: "zero", id: 0, want: false},
		{name: "unknown id", id: 99, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := statuses.IsValidStatus(tt.id)
			if got != tt.want {
				t.Fatalf("IsValidStatus(%d) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}
