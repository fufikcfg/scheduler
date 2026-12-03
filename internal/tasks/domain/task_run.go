package domain

// Статусы записи истории запусков (task_runs). Это строки, а не StatusID:
// INTERRUPTED не существует в справочнике task_statuses — прерванный запуск
// является событием истории, но не состоянием задачи.
//
// Событие task_unsupported в историю не пишется: исполнение не начиналось,
// а сам факт фиксируется состоянием задачи (DISABLED + last_error).
const (
	RunStatusSuccess     = "SUCCESS"
	RunStatusFailed      = "FAILED"
	RunStatusInterrupted = "INTERRUPTED"
)

// TaskRun — завершившийся запуск задачи. Метки — unix-секунды, как в tasks.
// StartedAt может быть nil для записей, у которых начало не зафиксировано.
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
