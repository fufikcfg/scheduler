package domain

import "github.com/fufikcfg/scheduler/internal/statuses"

type Task struct {
	ID           int64
	Name         string
	Enabled      bool
	Type         string
	Config       *string
	StatusID     statuses.StatusID
	LastStatusID *statuses.StatusID
	IntervalSec  int64
	NextRunAt    int64
	LastRunAt    *int64
	LastError    *string
	UpdatedAt    int64
	CreatedAt    int64
	LockedBy     *string
	LockedAt     *int64
}

func NewTaskUninitialized(
	name string,
	type_ string,
	config *string,
	intervalSec int64,
	enabled bool,
) Task {
	return Task{
		ID:          UninitializedID,
		Name:        name,
		Type:        type_,
		Config:      config,
		Enabled:     enabled,
		IntervalSec: intervalSec,
		UpdatedAt:   UninitializedUpdatedAt,
		CreatedAt:   UninitializedCreatedAt,
	}
}
