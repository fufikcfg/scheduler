package events

import "github.com/fufikcfg/scheduler/internal/statuses"

type EventType string

type Event struct {
	Type   EventType
	TaskID int64
	Status statuses.StatusID

	Started     *TaskStarted
	Finished    *TaskFinished
	Failed      *TaskFailed
	Interrupted *TaskInterrupted
	Unsupported *TaskUnsupported
}

type TaskStarted struct {
	WorkerID int
}

// TaskFinished/TaskFailed/TaskInterrupted несут метки запуска
// (StartedAt/FinishedAt, unix-секунды) — по ним lifecycle пишет историю
// запусков в task_runs; у завершённых и упавших есть ещё и вывод (Output),
// уже ограниченный исполнителем.
type TaskFinished struct {
	Output     string
	StartedAt  int64
	FinishedAt int64
}

type TaskFailed struct {
	Err        error
	Output     string
	StartedAt  int64
	FinishedAt int64
}

type TaskInterrupted struct {
	StartedAt  int64
	FinishedAt int64
}

type TaskUnsupported struct {
	Err error
}

func NewTaskStarted(taskID int64, workerID int) Event {
	return Event{
		Type:    EventTaskStarted,
		TaskID:  taskID,
		Status:  statuses.StatusRunning,
		Started: &TaskStarted{WorkerID: workerID},
	}
}

func NewTaskFinished(taskID int64, output string, startedAt, finishedAt int64) Event {
	return Event{
		Type:     EventTaskFinished,
		TaskID:   taskID,
		Status:   statuses.StatusSuccess,
		Finished: &TaskFinished{Output: output, StartedAt: startedAt, FinishedAt: finishedAt},
	}
}

func NewTaskFailed(taskID int64, err error, output string, startedAt, finishedAt int64) Event {
	return Event{
		Type:   EventTaskFailed,
		TaskID: taskID,
		Status: statuses.StatusFailed,
		Failed: &TaskFailed{Err: err, Output: output, StartedAt: startedAt, FinishedAt: finishedAt},
	}
}

func NewTaskInterrupted(taskID int64, startedAt, finishedAt int64) Event {
	return Event{
		Type:        EventTaskInterrupted,
		TaskID:      taskID,
		Status:      statuses.StatusPending,
		Interrupted: &TaskInterrupted{StartedAt: startedAt, FinishedAt: finishedAt},
	}
}

func NewTaskUnsupported(taskID int64, err error) Event {
	return Event{
		Type:        EventTaskUnsupported,
		TaskID:      taskID,
		Status:      statuses.StatusDisabled,
		Unsupported: &TaskUnsupported{Err: err},
	}
}

const (
	EventTaskStarted     EventType = "task_started"
	EventTaskFinished    EventType = "task_finished"
	EventTaskFailed      EventType = "task_failed"
	EventTaskInterrupted EventType = "task_interrupted"
	EventTaskUnsupported EventType = "task_unsupported"
)

type Sink interface {
	Send(event Event)
}
