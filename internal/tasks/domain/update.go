package domain

// TaskUpdate — полное описание полей, которые пишет UpdateDefinition.
// NextRunAt == nil оставляет колонку next_run_at без изменений.
type TaskUpdate struct {
	Name        string
	Type        string
	Config      *string
	IntervalSec int64
	Enabled     bool
	StatusID    int64
	NextRunAt   *int64
	UpdatedAt   int64
}
