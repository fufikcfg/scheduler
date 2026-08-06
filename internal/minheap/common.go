package minheap

import "github.com/fufikcfg/scheduler/internal/tasks/domain"

type TaskHeap []*domain.Task

func (th *TaskHeap) Len() int {
	return len(*th)
}

func (th *TaskHeap) Less(i, j int) bool {
	return (*th)[i].NextRunAt < (*th)[j].NextRunAt
}

func (th *TaskHeap) Swap(i, j int) {
	(*th)[i], (*th)[j] = (*th)[j], (*th)[i]
}

func (th *TaskHeap) Push(x any) {
	*th = append(*th, x.(*domain.Task))
}

func (th *TaskHeap) Pop() any {
	old := *th
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*th = old[0 : n-1]
	return item
}
