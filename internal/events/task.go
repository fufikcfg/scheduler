package events

import "github.com/fufikcfg/scheduler/internal/statuses"

type EventType string

type Event struct {
	Type   EventType
	TaskID int64
	Status statuses.StatusID
	Data   map[string]any
}

func NewEvent(
	eventType EventType,
	taskID int64,
	status statuses.StatusID,
	data map[string]any,
) Event {
	return Event{
		Type:   eventType,
		TaskID: taskID,
		Status: status,
		Data:   data,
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
