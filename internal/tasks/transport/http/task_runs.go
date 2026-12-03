package taskshttp

import (
	"net/http"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

// TaskRunDTOResponse — запись истории запусков в ответах API.
// Метки — unix-секунды, как у Task.
type TaskRunDTOResponse struct {
	ID         int64   `json:"id"`
	TaskID     int64   `json:"taskId"`
	StartedAt  *int64  `json:"startedAt"`
	FinishedAt int64   `json:"finishedAt"`
	Status     string  `json:"status"`
	Error      *string `json:"error"`
	OutputHead *string `json:"outputHead"`
}

func TaskRunDTOFromDomain(run domain.TaskRun) TaskRunDTOResponse {
	return TaskRunDTOResponse{
		ID:         run.ID,
		TaskID:     run.TaskID,
		StartedAt:  run.StartedAt,
		FinishedAt: run.FinishedAt,
		Status:     run.Status,
		Error:      run.Error,
		OutputHead: run.OutputHead,
	}
}

// ListTaskRuns — GET /tasks/{id}/runs: история запусков, свежие первыми.
// Пагинация (limit/offset) и fields= — как у GET /tasks.
func (h *TasksHandler) ListTaskRuns(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	taskID, err := parseTaskID(r)
	if err != nil {
		responseHandler.Error(err, "failed validate task id")
		return
	}

	query := r.URL.Query()
	limit, offset, err := h.parsePagination(query.Get("limit"), query.Get("offset"))
	if err != nil {
		responseHandler.Error(err, "failed validate list task runs")
		return
	}

	result, err := h.taskService.ListTaskRuns(ctx, taskID, limit, offset)
	if err != nil {
		responseHandler.Error(err, "failed list task runs")
		return
	}

	items := make([]TaskRunDTOResponse, 0, len(result.Items))
	for _, run := range result.Items {
		items = append(items, TaskRunDTOFromDomain(run))
	}

	payload, err := response.SelectFields(items, query.Get("fields"))
	if err != nil {
		responseHandler.Error(err, "failed validate list task runs")
		return
	}

	responseHandler.SuccessList(http.StatusOK, payload, response.ListMeta{
		Limit:  limit,
		Offset: offset,
		Total:  result.Total,
	})
}
