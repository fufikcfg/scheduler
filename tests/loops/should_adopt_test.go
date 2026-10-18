package loops_test

import (
	"testing"

	"github.com/fufikcfg/scheduler/internal/loops"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func TestShouldAdopt(t *testing.T) {
	scheduled := task(1, 100, 20)

	tests := []struct {
		name      string
		inFlight  bool
		scheduled *domain.Task
		stored    domain.Task
		want      bool
	}{
		{
			name:      "in flight stays untouched",
			inFlight:  true,
			scheduled: &scheduled,
			stored:    task(1, 50, 30),
			want:      false,
		},
		{
			name:     "in flight even when heap has no copy",
			inFlight: true,
			stored:   task(1, 50, 30),
			want:     false,
		},
		{
			name:   "missing from heap is added",
			stored: task(1, 50, 10),
			want:   true,
		},
		{
			name:      "older database row does not replace a newer heap entry",
			scheduled: &scheduled,
			stored:    task(1, 50, 10),
			want:      false,
		},
		{
			name:      "same update time does not roll next run backward",
			scheduled: &scheduled,
			stored:    task(1, 80, 20),
			want:      false,
		},
		{
			name:      "same update time and same next run stays",
			scheduled: &scheduled,
			stored:    task(1, 100, 20),
			want:      false,
		},
		{
			name:      "same update time adopts a later next run",
			scheduled: &scheduled,
			stored:    task(1, 150, 20),
			want:      true,
		},
		{
			name:      "newer database row replaces the heap entry",
			scheduled: &scheduled,
			stored:    task(1, 40, 30),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := loops.ShouldAdopt(tt.inFlight, tt.scheduled, tt.stored)
			if got != tt.want {
				t.Fatalf("ShouldAdopt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func task(id, nextRunAt, updatedAt int64) domain.Task {
	return domain.Task{
		ID:        id,
		NextRunAt: nextRunAt,
		UpdatedAt: updatedAt,
	}
}
