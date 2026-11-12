package workers_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/handler"
	"github.com/fufikcfg/scheduler/internal/workers"
)

type fakeSink struct {
	mu     sync.Mutex
	events []events.Event
}

func (s *fakeSink) Send(event events.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
}

func (s *fakeSink) types() []events.EventType {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]events.EventType, len(s.events))
	for i, e := range s.events {
		out[i] = e.Type
	}
	return out
}

type fakeExecutor struct {
	result handler.Result
	err    error
	block  bool
}

func (e *fakeExecutor) ValidateConfig(config *string) error { return nil }

func (e *fakeExecutor) Execute(ctx context.Context, task domain.Task) (handler.Result, error) {
	if e.block {
		<-ctx.Done()
		return handler.Result{}, ctx.Err()
	}
	return e.result, e.err
}

func newWorker(t *testing.T, sink events.Sink, registry *handler.Registry, grace time.Duration) (*workers.Worker, chan *domain.Task) {
	t.Helper()
	bundle, err := logger.NewBundle(config.LoggerConfig{
		Level:    "error",
		Path:     t.TempDir(),
		Format:   "inline",
		AppName:  "scheduler",
		MaxBytes: 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { bundle.Close() })

	jobs := make(chan *domain.Task, 1)
	return workers.NewWorker(bundle.Runtime, jobs, registry, sink, 1, grace), jobs
}

func runOne(t *testing.T, ctx context.Context, w *workers.Worker, jobs chan *domain.Task, task *domain.Task) {
	t.Helper()
	w.Start(ctx)
	jobs <- task
	w.Stop()
}

func taskOf(id int64, taskType string) *domain.Task {
	return &domain.Task{ID: id, Name: "t", Type: taskType, Enabled: true}
}

func TestWorkerSendsStartedAndFinished(t *testing.T) {
	registry := handler.NewHandlerRegistry()
	registry.Register("fake", &fakeExecutor{result: handler.Result{Output: "ok"}})
	sink := &fakeSink{}

	w, jobs := newWorker(t, sink, registry, time.Second)
	runOne(t, context.Background(), w, jobs, taskOf(1, "fake"))

	want := []events.EventType{events.EventTaskStarted, events.EventTaskFinished}
	assertTypes(t, sink.types(), want)
}

func TestWorkerSendsStartedAndFailed(t *testing.T) {
	registry := handler.NewHandlerRegistry()
	registry.Register("fake", &fakeExecutor{err: errors.New("boom")})
	sink := &fakeSink{}

	w, jobs := newWorker(t, sink, registry, time.Second)
	runOne(t, context.Background(), w, jobs, taskOf(2, "fake"))

	want := []events.EventType{events.EventTaskStarted, events.EventTaskFailed}
	assertTypes(t, sink.types(), want)
}

func TestWorkerDisablesTaskWithUnknownType(t *testing.T) {
	registry := handler.NewHandlerRegistry()
	sink := &fakeSink{}

	w, jobs := newWorker(t, sink, registry, time.Second)
	runOne(t, context.Background(), w, jobs, taskOf(3, "removed-type"))

	want := []events.EventType{events.EventTaskUnsupported}
	assertTypes(t, sink.types(), want)
}

func TestWorkerInterruptedOnShutdownAfterGrace(t *testing.T) {
	registry := handler.NewHandlerRegistry()
	registry.Register("fake", &fakeExecutor{block: true})
	sink := &fakeSink{}

	w, jobs := newWorker(t, sink, registry, 10*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	w.Start(ctx)
	jobs <- taskOf(4, "fake")

	time.Sleep(50 * time.Millisecond)
	cancel()
	w.Stop()

	want := []events.EventType{events.EventTaskStarted, events.EventTaskInterrupted}
	assertTypes(t, sink.types(), want)
}

func TestWorkerNoInterruptBeforeGraceExpires(t *testing.T) {
	registry := handler.NewHandlerRegistry()
	registry.Register("fake", &fakeExecutor{err: errors.New("real failure")})
	sink := &fakeSink{}

	w, jobs := newWorker(t, sink, registry, time.Hour)

	ctx, cancel := context.WithCancel(context.Background())
	w.Start(ctx)
	jobs <- taskOf(5, "fake")
	cancel()
	w.Stop()

	want := []events.EventType{events.EventTaskStarted, events.EventTaskFailed}
	assertTypes(t, sink.types(), want)
}

func assertTypes(t *testing.T, got, want []events.EventType) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("events = %v, want %v", got, want)
		}
	}
}
