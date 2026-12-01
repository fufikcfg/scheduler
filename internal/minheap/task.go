package minheap

import (
	"container/heap"
	"sync"
	"time"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

// taskItems — куча container/heap. Наружу не торчит: Push/Pop в обход
// TaskHeap ломают мьютекс и инвариант «один id — один слот».
type taskItems struct {
	items []*domain.Task
	index map[int64]int
}

func (t *taskItems) Len() int {
	return len(t.items)
}

func (t *taskItems) Less(i, j int) bool {
	if t.items[i].NextRunAt != t.items[j].NextRunAt {
		return t.items[i].NextRunAt < t.items[j].NextRunAt
	}
	return t.items[i].ID < t.items[j].ID
}

func (t *taskItems) Swap(i, j int) {
	t.items[i], t.items[j] = t.items[j], t.items[i]
	t.index[t.items[i].ID] = i
	t.index[t.items[j].ID] = j
}

func (t *taskItems) Push(x any) {
	task := x.(*domain.Task)
	t.index[task.ID] = len(t.items)
	t.items = append(t.items, task)
}

func (t *taskItems) Pop() any {
	n := len(t.items)
	task := t.items[n-1]
	t.items[n-1] = nil
	t.items = t.items[:n-1]
	delete(t.index, task.ID)
	return task
}

type TaskHeap struct {
	mu       sync.RWMutex
	items    taskItems
	inFlight map[int64]int64
	changed  chan struct{}
}

func NewTaskHeap() *TaskHeap {
	h := &TaskHeap{
		items: taskItems{
			items: make([]*domain.Task, 0),
			index: make(map[int64]int),
		},
		inFlight: make(map[int64]int64),
		changed:  make(chan struct{}, 1),
	}
	heap.Init(&h.items)
	return h
}

func (h *TaskHeap) Changed() <-chan struct{} {
	return h.changed
}

func (h *TaskHeap) Len() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.items.Len()
}

func (h *TaskHeap) PushTask(task *domain.Task) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(task.ID)
	heap.Push(&h.items, cloneTask(task))
	h.signalLocked()
}

func (h *TaskHeap) PopTask() *domain.Task {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.items.Len() == 0 {
		return nil
	}

	return heap.Pop(&h.items).(*domain.Task)
}

func (h *TaskHeap) PopDueAndMarkInFlight(now int64) *domain.Task {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.items.Len() == 0 {
		return nil
	}

	task := h.items.items[0]
	if task.NextRunAt > now {
		return nil
	}

	popped := heap.Pop(&h.items).(*domain.Task)
	h.inFlight[popped.ID] = now
	return popped
}

func (h *TaskHeap) Peek() *domain.Task {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if h.items.Len() == 0 {
		return nil
	}

	return cloneTask(h.items.items[0])
}

func (h *TaskHeap) Contains(taskID int64) bool {
	return h.Get(taskID) != nil
}

func (h *TaskHeap) Get(taskID int64) *domain.Task {
	h.mu.RLock()
	defer h.mu.RUnlock()

	i, ok := h.items.index[taskID]
	if !ok {
		return nil
	}
	return cloneTask(h.items.items[i])
}

func (h *TaskHeap) Upsert(task *domain.Task) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(task.ID)
	heap.Push(&h.items, cloneTask(task))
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
	i, ok := h.items.index[taskID]
	if !ok {
		return
	}
	heap.Remove(&h.items, i)
}

func cloneTask(task *domain.Task) *domain.Task {
	if task == nil {
		return nil
	}
	return new(*task)
}
