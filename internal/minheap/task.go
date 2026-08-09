package minheap

import (
	"container/heap"
	"sync"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type TaskHeap struct {
	mu    sync.RWMutex
	items []*domain.Task
}

func NewTaskHeap() *TaskHeap {
	h := &TaskHeap{
		items: make([]*domain.Task, 0),
	}
	heap.Init(h)
	return h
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
	heap.Push(h, task)
}

func (h *TaskHeap) PopTask() *domain.Task {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.items) == 0 {
		return nil
	}

	return heap.Pop(h).(*domain.Task)
}

func (h *TaskHeap) Peek() *domain.Task {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.items) == 0 {
		return nil
	}

	return h.items[0]
}

func (h *TaskHeap) Contains(taskID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, task := range h.items {
		if task.ID == taskID {
			return true
		}
	}
	return false
}
