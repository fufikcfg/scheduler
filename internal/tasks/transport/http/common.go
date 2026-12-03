package taskshttp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"github.com/fufikcfg/scheduler/internal/tasks/transport"
	"github.com/go-chi/chi/v5"
)

// TaskDTOResponse — задача в ответах API. Числовые поля — числа, без
// строкового id: асимметрии «id строкой, остальное числами» больше нет.
type TaskDTOResponse struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Enabled     bool            `json:"enabled"`
	Type        string          `json:"type"`
	Config      json.RawMessage `json:"config"`
	Status      string          `json:"status"`
	LastStatus  *string         `json:"lastStatus"`
	IntervalSec int64           `json:"intervalSec"`
	NextRunAt   int64           `json:"nextRunAt"`
	LastRunAt   *int64          `json:"lastRunAt"`
	LastError   *string         `json:"lastError"`
	LockedBy    *string         `json:"lockedBy"`
	LockedAt    *int64          `json:"lockedAt"`
	UpdatedAt   int64           `json:"updatedAt"`
	CreatedAt   int64           `json:"createdAt"`
}

func TaskDTOFromDomain(task domain.Task) TaskDTOResponse {
	var config json.RawMessage
	if task.Config != nil {
		config = json.RawMessage(*task.Config)
	}

	var lastStatus *string
	if task.LastStatusID != nil {
		name := task.LastStatusID.String()
		lastStatus = &name
	}

	return TaskDTOResponse{
		ID:          task.ID,
		Name:        task.Name,
		Enabled:     task.Enabled,
		Type:        task.Type,
		Config:      config,
		Status:      task.StatusID.String(),
		LastStatus:  lastStatus,
		IntervalSec: task.IntervalSec,
		NextRunAt:   task.NextRunAt,
		LastRunAt:   task.LastRunAt,
		LastError:   task.LastError,
		LockedBy:    task.LockedBy,
		LockedAt:    task.LockedAt,
		UpdatedAt:   task.UpdatedAt,
		CreatedAt:   task.CreatedAt,
	}
}

func configFromRaw(raw json.RawMessage) *string {
	if len(raw) == 0 {
		return nil
	}
	return new(string(raw))
}

func parseTaskID(r *http.Request) (int64, error) {
	return transport.ParseTaskID(chi.URLParam(r, "id"))
}

// tasksBasePath повторяет префикс роутера ("api") и версию ("v1"),
// см. server.Router.registerSingle; нужен для заголовка Location.
const tasksBasePath = "/api/v1/tasks"

func taskLocation(taskID int64) string {
	return tasksBasePath + "/" + strconv.FormatInt(taskID, 10)
}

// validateTaskType — проверка type на уровне запроса: ошибка уходит в fields
// ответа 400 до похода в service. Бизнес-валидацию config под конкретный тип
// это не заменяет — она остаётся в service через реестр исполнителей.
func (h *TasksHandler) validateTaskType(taskType string) error {
	if slices.Contains(h.allowedTypes, taskType) {
		return nil
	}
	return apperr.NewValidationError(apperr.FieldError{
		Name:    "type",
		Message: fmt.Sprintf("unknown task type %q", taskType),
	})
}
