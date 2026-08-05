package domain

type Task struct {
	ID          int64
	Name        string
	Enabled     bool
	Type        string
	Payload     *string
	StatusID    int64
	IntervalSec int64
	NextRunAt   int64
	LastRunAt   *int64
	LastError   *string
	UpdatedAt   int64
	CreatedAt   int64
	LockedBy    *string
	LockedAt    *int64
}

func NewTask(
	id int64,
	name string,
	type_ string,
	payload *string,
	intervalSec int64,
	nextRunAt int64,
	updatedAt int64,
	createdAt int64,
) Task {
	return Task{
		ID:          id,
		Name:        name,
		Type:        type_,
		Payload:     payload,
		IntervalSec: intervalSec,
		NextRunAt:   nextRunAt,
		UpdatedAt:   updatedAt,
		CreatedAt:   createdAt,
	}
}

func NewTaskUninitialized(
	name string,
	type_ string,
	payload *string,
	intervalSec int64,
) Task {
	return Task{
		ID:          UninitializedID,
		Name:        name,
		Type:        type_,
		Payload:     payload,
		IntervalSec: intervalSec,
		NextRunAt:   intervalSec,
		UpdatedAt:   UninitializedUpdatedAt,
		CreatedAt:   UninitializedCreatedAt,
	}
}
