package schedule_test

import (
	"testing"

	"github.com/fufikcfg/scheduler/internal/schedule"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func TestTaskQueueUpsertOrdersByNextRunThenID(t *testing.T) {
	h := schedule.NewTaskQueue()
	h.Upsert(task(2, 100, "later"))
	h.Upsert(task(5, 50, "sooner"))
	h.Upsert(task(1, 100, "same time, smaller id"))

	got := popDueIDs(t, h, 100)
	want := []int64{5, 1, 2}
	if len(got) != len(want) {
		t.Fatalf("popped %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("popped %v, want %v", got, want)
		}
	}
}

func TestTaskQueueUpsertReplacesSameID(t *testing.T) {
	h := schedule.NewTaskQueue()
	h.Upsert(task(7, 100, "first"))
	h.Upsert(task(7, 40, "second"))

	if h.Len() != 1 {
		t.Fatalf("heap length = %d, want 1", h.Len())
	}
	got := h.Peek()
	if got == nil || got.NextRunAt != 40 || got.Name != "second" {
		t.Fatalf("peek = %+v, want id 7 next 40 name second", got)
	}
}

func TestTaskQueueStoresCopies(t *testing.T) {
	h := schedule.NewTaskQueue()
	original := task(3, 10, "original")
	h.Upsert(original)
	original.Name = "changed outside"

	peeked := h.Peek()
	if peeked.Name != "original" {
		t.Fatalf("peek name = %q after outside change", peeked.Name)
	}
	peeked.Name = "changed peek"

	again := h.Peek()
	if again.Name != "original" {
		t.Fatalf("peek name = %q after peek mutation", again.Name)
	}
}

func TestTaskQueuePopDueMarksInFlight(t *testing.T) {
	h := schedule.NewTaskQueue()
	h.Upsert(task(4, 100, "due"))
	h.Upsert(task(8, 300, "future"))

	if got := h.PopDueAndMarkInFlight(50); got != nil {
		t.Fatalf("pop before due time = %+v, want nil", got)
	}
	if h.Len() != 2 {
		t.Fatalf("length after early pop = %d, want 2", h.Len())
	}

	got := h.PopDueAndMarkInFlight(100)
	if got == nil || got.ID != 4 {
		t.Fatalf("pop at due time = %+v, want id 4", got)
	}
	if h.Get(4) != nil {
		t.Fatal("due task stayed in the heap")
	}
	if !h.IsInFlight(4) {
		t.Fatal("due task was not marked in flight")
	}
	if h.IsInFlight(8) {
		t.Fatal("future task was marked in flight")
	}

	if next := h.PopDueAndMarkInFlight(100); next != nil {
		t.Fatalf("second pop = %+v, want nil", next)
	}
	if h.Peek() == nil || h.Peek().ID != 8 {
		t.Fatalf("peek after due pop = %+v, want id 8", h.Peek())
	}
}

func TestTaskQueueClearAndExpireInFlight(t *testing.T) {
	h := schedule.NewTaskQueue()
	h.Upsert(task(1, 10, "a"))
	h.Upsert(task(2, 20, "b"))
	h.PopDueAndMarkInFlight(10)
	h.PopDueAndMarkInFlight(30)

	h.ExpireInFlight(10)
	if h.IsInFlight(1) {
		t.Fatal("task marked at 10 is still in flight after expire 10")
	}
	if !h.IsInFlight(2) {
		t.Fatal("task marked at 30 was expired at 10")
	}

	h.ClearInFlight(2)
	if h.IsInFlight(2) {
		t.Fatal("cleared task is still in flight")
	}
}

func TestTaskQueueIndexSurvivesRemoveAndUpsert(t *testing.T) {
	h := schedule.NewTaskQueue()
	h.Upsert(task(1, 30, "a"))
	h.Upsert(task(2, 10, "b"))
	h.Upsert(task(3, 20, "c"))

	h.Remove(3)
	h.Upsert(task(1, 5, "a moved"))

	got := popDueIDs(t, h, 100)
	want := []int64{1, 2}
	if len(got) != len(want) {
		t.Fatalf("popped %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("popped %v, want %v", got, want)
		}
	}
	if h.Get(1) != nil || h.Get(3) != nil {
		t.Fatal("popped or removed task is still indexed")
	}
}

func TestTaskQueueRemove(t *testing.T) {
	h := schedule.NewTaskQueue()
	h.Upsert(task(1, 10, "a"))
	h.Upsert(task(2, 20, "b"))

	h.Remove(1)
	if h.Get(1) != nil {
		t.Fatal("removed task is still in the heap")
	}
	if h.Len() != 1 || h.Peek().ID != 2 {
		t.Fatalf("heap after remove = len %d peek %+v", h.Len(), h.Peek())
	}
}

func TestTaskQueueChangedSignalsOnceUntilRead(t *testing.T) {
	h := schedule.NewTaskQueue()

	h.Upsert(task(1, 10, "a"))
	h.Upsert(task(2, 20, "b"))
	assertSignaled(t, h)
	assertQuiet(t, h)

	h.Upsert(task(3, 30, "c"))
	assertSignaled(t, h)
}

func TestTaskQueueEmpty(t *testing.T) {
	h := schedule.NewTaskQueue()
	if h.Peek() != nil {
		t.Fatalf("peek empty = %+v, want nil", h.Peek())
	}
	if h.PopDueAndMarkInFlight(1) != nil {
		t.Fatal("pop empty returned a task")
	}
	if h.Get(1) != nil {
		t.Fatal("get on empty heap returned a task")
	}
}

func popDueIDs(t *testing.T, h *schedule.TaskQueue, now int64) []int64 {
	t.Helper()
	var ids []int64
	for {
		task := h.PopDueAndMarkInFlight(now)
		if task == nil {
			return ids
		}
		ids = append(ids, task.ID)
	}
}

func assertSignaled(t *testing.T, h *schedule.TaskQueue) {
	t.Helper()
	select {
	case <-h.Changed():
	default:
		t.Fatal("Changed() had no signal")
	}
}

func assertQuiet(t *testing.T, h *schedule.TaskQueue) {
	t.Helper()
	select {
	case <-h.Changed():
		t.Fatal("Changed() signaled again before the next edit")
	default:
	}
}

func task(id, nextRunAt int64, name string) *domain.Task {
	return &domain.Task{
		ID:        id,
		Name:      name,
		NextRunAt: nextRunAt,
	}
}
