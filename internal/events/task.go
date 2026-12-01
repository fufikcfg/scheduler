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
	Unsupported *TaskUnsupported
}

type TaskStarted struct {
	WorkerID int
}

type TaskFinished struct {
	Output string
}

type TaskFailed struct {
	Err error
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

func NewTaskFinished(taskID int64, output string) Event {
	return Event{
		Type:     EventTaskFinished,
		TaskID:   taskID,
		Status:   statuses.StatusSuccess,
		Finished: &TaskFinished{Output: output},
	}
}

func NewTaskFailed(taskID int64, err error) Event {
	return Event{
		Type:   EventTaskFailed,
		TaskID: taskID,
		Status: statuses.StatusFailed,
		Failed: &TaskFailed{Err: err},
	}
}

func NewTaskInterrupted(taskID int64) Event {
	return Event{
		Type:   EventTaskInterrupted,
		TaskID: taskID,
		Status: statuses.StatusPending,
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
	// На будущее, сейчас не используется
	//EventTaskCreated     EventType = "task_created"
	//EventTaskNextRunAt   EventType = "task_next_run_at"
	//EventTaskLastRunAt   EventType = "task_last_run_at"
	//EventTaskLockedAt    EventType = "task_locked_at"
	//EventTaskLockedBy    EventType = "task_locked_by"
	EventTaskStarted     EventType = "task_started"
	EventTaskFinished    EventType = "task_finished"
	EventTaskFailed      EventType = "task_failed"
	EventTaskInterrupted EventType = "task_interrupted"
	EventTaskUnsupported EventType = "task_unsupported"
)

type Sink interface {
	Send(event Event)
}
