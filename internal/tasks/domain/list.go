package domain

import "github.com/fufikcfg/scheduler/internal/statuses"

type ListFilter struct {
	Enabled      *bool
	Type         *string
	StatusID     *statuses.StatusID
	LastStatusID *statuses.StatusID
	Limit        int
	Offset       int
}

type ListResult struct {
	Items []Task
	Total int64
}
