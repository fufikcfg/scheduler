package domain

const (
	RunStatusSuccess     = "SUCCESS"
	RunStatusFailed      = "FAILED"
	RunStatusInterrupted = "INTERRUPTED"
)

type TaskRun struct {
	ID         int64
	TaskID     int64
	StartedAt  *int64
	FinishedAt int64
	Status     string
	Error      *string
	OutputHead *string
}

type TaskRunListFilter struct {
	TaskID int64
	Limit  int
	Offset int
}

type TaskRunListResult struct {
	Items []TaskRun
	Total int64
}
