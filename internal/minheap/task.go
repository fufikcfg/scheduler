package minheap

import (
	"container/heap"
	"sync"
	"time"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type TaskHeap struct {
	mu       sync.RWMutex
	items    []*domain.Task
	inFlight map[int64]int64
	changed  chan struct{}
}

func NewTaskHeap() *TaskHeap {
	h := &TaskHeap{
		items:    make([]*domain.Task, 0),
		inFlight: make(map[int64]int64),
		changed:  make(chan struct{}, 1),
	}
	heap.Init(h)
	return h
}

func (h *TaskHeap) Changed() <-chan struct{} {
	return h.changed
}

func (h *TaskHeap) Len() int {
	return len(h.items)
}

func (h *TaskHeap) Less(i, j int) bool {
	if h.items[i].NextRunAt != h.items[j].NextRunAt {
		return h.items[i].NextRunAt < h.items[j].NextRunAt
	}
	return h.items[i].ID < h.items[j].ID
}

func (h *TaskHeap) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *TaskHeap) Push(x any) {
	h.items = append(h.items, x.(*domain.Task))
}

func (h *TaskHeap) Pop() any {
	old := h.items
	n := len(old)
	task := old[n-1]
	old[n-1] = nil
	h.items = old[:n-1]
	return task
}

func (h *TaskHeap) PushTask(task *domain.Task) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(task.ID)
	heap.Push(h, cloneTask(task))
	h.signalLocked()
}

func (h *TaskHeap) PopTask() *domain.Task {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.items) == 0 {
		return nil
	}

	return heap.Pop(h).(*domain.Task)
}

func (h *TaskHeap) PopDueAndMarkInFlight(now int64) *domain.Task {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.items) == 0 {
		return nil
	}

	task := h.items[0]
	if task.NextRunAt > now {
		return nil
	}

	popped := heap.Pop(h).(*domain.Task)
	h.inFlight[popped.ID] = now
	return popped
}

func (h *TaskHeap) Peek() *domain.Task {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.items) == 0 {
		return nil
	}

	return cloneTask(h.items[0])
}

func (h *TaskHeap) Contains(taskID int64) bool {
	return h.Get(taskID) != nil
}

func (h *TaskHeap) Get(taskID int64) *domain.Task {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, task := range h.items {
		if task.ID == taskID {
			return cloneTask(task)
		}
	}
	return nil
}

func (h *TaskHeap) Upsert(task *domain.Task) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(task.ID)
	heap.Push(h, cloneTask(task))
	h.signalLocked()
}

func (h *TaskHeap) Remove(taskID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(taskID)
	h.signalLocked()
}

func (h *TaskHeap) MarkInFlight(taskID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.inFlight[taskID] = time.Now().Unix()
}

func (h *TaskHeap) ClearInFlight(taskID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.inFlight, taskID)
}

func (h *TaskHeap) IsInFlight(taskID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.inFlight[taskID]
	return ok
}

func (h *TaskHeap) ExpireInFlight(beforeUnix int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, since := range h.inFlight {
		if since <= beforeUnix {
			delete(h.inFlight, id)
		}
	}
}

func (h *TaskHeap) signalLocked() {
	select {
	case h.changed <- struct{}{}:
	default:
	}
}

func (h *TaskHeap) removeLocked(taskID int64) {
	for {
		found := false
		for i, task := range h.items {
			if task.ID == taskID {
				heap.Remove(h, i)
				found = true
				break
			}
		}
		if !found {
			return
		}
	}
}

func cloneTask(task *domain.Task) *domain.Task {
	if task == nil {
		return nil
	}
	return new(*task)
}
