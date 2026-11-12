package domain

type Task struct {
	ID           int64
	Name         string
	Enabled      bool
	Type         string
	Config       *string
	StatusID     int64
	LastStatusID *int64
	IntervalSec  int64
	NextRunAt    int64
	LastRunAt    *int64
	LastError    *string
	UpdatedAt    int64
	CreatedAt    int64
	LockedBy     *string
	LockedAt     *int64
}

// На будущее, сейчас не используется
//func NewTask(
//	id int64,
//	name string,
//	config string,
//	payload *string,
//	intervalSec int64,
//	nextRunAt int64,
//	updatedAt int64,
//	createdAt int64,
//) Task {
//	return Task{
//		ID:          id,
//		Name:        name,
//		Type:        config,
//		Config:      payload,
//		IntervalSec: intervalSec,
//		NextRunAt:   nextRunAt,
//		UpdatedAt:   updatedAt,
//		CreatedAt:   createdAt,
//	}
//}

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
		NextRunAt:   intervalSec,
		UpdatedAt:   UninitializedUpdatedAt,
		CreatedAt:   UninitializedCreatedAt,
	}
}
