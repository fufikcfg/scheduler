package domain

import "github.com/fufikcfg/scheduler/internal/statuses"

type TaskUpdate struct {
	Name        string
	Type        string
	Config      *string
	IntervalSec int64
	Enabled     bool
	StatusID    statuses.StatusID
	NextRunAt   *int64
	UpdatedAt   int64
}
