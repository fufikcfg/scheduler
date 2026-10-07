package http

import (
	"net/http"
	"strconv"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

func (h *TasksHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	taskID, err := parseTaskID(r)
	if err != nil {
		responseHandler.Error(err, "failed validate task id")
		return
	}

	task, err := h.taskService.GetTask(ctx, taskID)
	if err != nil {
		responseHandler.Error(err, "failed get task")
		return
	}

	payload, err := response.SelectFields(TaskDTOFromDomain(task), r.URL.Query().Get("fields"))
	if err != nil {
		responseHandler.Error(err, "failed validate get task")
		return
	}

	responseHandler.Success(http.StatusOK, payload)
}

func (h *TasksHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	taskID, err := parseTaskID(r)
	if err != nil {
		responseHandler.Error(err, "failed validate task id")
		return
	}

	if err := h.taskService.DeleteTask(ctx, taskID); err != nil {
		responseHandler.Error(err, "failed delete task")
		return
	}

	responseHandler.Success(http.StatusOK, map[string]string{
		"id": strconv.FormatInt(taskID, 10),
	})
}

func (h *TasksHandler) EnableTask(w http.ResponseWriter, r *http.Request) {
	h.setEnabled(w, r, true)
}

func (h *TasksHandler) DisableTask(w http.ResponseWriter, r *http.Request) {
	h.setEnabled(w, r, false)
}

func (h *TasksHandler) setEnabled(w http.ResponseWriter, r *http.Request, enabled bool) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	taskID, err := parseTaskID(r)
	if err != nil {
		responseHandler.Error(err, "failed validate task id")
		return
	}

	if enabled {
		err = h.taskService.MarkAsEnabled(ctx, taskID)
	} else {
		err = h.taskService.MarkAsDisabled(ctx, taskID)
	}
	if err != nil {
		msg := "failed disable task"
		if enabled {
			msg = "failed enable task"
		}
		responseHandler.Error(err, msg)
		return
	}

	task, err := h.taskService.GetTask(ctx, taskID)
	if err != nil {
		responseHandler.Error(err, "failed get task")
		return
	}

	responseHandler.Success(http.StatusOK, TaskDTOFromDomain(task))
}

func (h *TasksHandler) RunTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	responseHandler := response.NewResponse(logger.FromContext(ctx), w)

	taskID, err := parseTaskID(r)
	if err != nil {
		responseHandler.Error(err, "failed validate task id")
		return
	}

	task, err := h.taskService.RunTaskNow(ctx, taskID)
	if err != nil {
		responseHandler.Error(err, "failed run task")
		return
	}

	responseHandler.Success(http.StatusAccepted, TaskDTOFromDomain(task))
}
