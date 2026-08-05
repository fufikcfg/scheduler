package http

import (
	"strconv"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type TaskDTOResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TaskDTOFromDomain(task domain.Task) TaskDTOResponse {
	return TaskDTOResponse{
		ID:   strconv.FormatInt(task.ID, 10),
		Name: task.Name,
	}
}

func domainFromDTO(d CreateTaskRequest) domain.Task {
	return domain.NewTaskUninitialized(
		d.Name,
		d.Type,
		d.Payload,
		d.IntervalSec,
	)
}
