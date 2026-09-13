package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/fufikcfg/scheduler/internal/loops"
	"go.uber.org/zap"

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type ShellConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	WorkDir string   `json:"work_dir,omitempty"`
	Timeout int      `json:"timeout_seconds,omitempty"`
}

type ShellHandler struct {
	logger   *logger.Logger
	observer *loops.Observer
}

func NewShellHandler(log *logger.Logger, obs *loops.Observer) *ShellHandler {
	return &ShellHandler{
		logger:   log,
		observer: obs,
	}
}

func (h *ShellHandler) Before(ctx context.Context, task *domain.Task, data map[string]interface{}) error {
	if task.Config == nil {
		return fmt.Errorf("task %d: config is empty", task.ID)
	}

	var cfg ShellConfig
	if err := json.Unmarshal([]byte(*task.Config), &cfg); err != nil {
		return fmt.Errorf("task %d: invalid config: %w", task.ID, err)
	}

	if cfg.Command == "" {
		return fmt.Errorf("task %d: command is empty", task.ID)
	}

	data["config"] = &cfg

	h.observer.Send(events.NewEvent(
		events.EventTaskStarted,
		task.ID,
		statuses.StatusRunning,
		map[string]interface{}{
			"worker_id": data["worker_id"],
		},
	))

	return nil
}

func (h *ShellHandler) Execute(ctx context.Context, task *domain.Task, data map[string]interface{}) (*TaskResult, error) {
	cfg := data["config"].(*ShellConfig)

	timeout := 30 * time.Second
	if cfg.Timeout > 0 {
		timeout = time.Duration(cfg.Timeout) * time.Second
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, cfg.Command, cfg.Args...)
	if cfg.WorkDir != "" {
		cmd.Dir = cfg.WorkDir
	}

	start := time.Now()
	output, err := cmd.CombinedOutput()
	duration := time.Since(start)

	data["output"] = string(output)

	if err != nil {
		h.observer.Send(events.NewEvent(
			events.EventTaskFailed,
			task.ID,
			statuses.StatusFailed,
			map[string]interface{}{
				"error":        err,
				"interval_sec": task.IntervalSec,
			},
		))

		return &TaskResult{
			Success: false,
			Error:   fmt.Errorf("exit error: %w", err),
		}, nil
	}

	return &TaskResult{
		Success: true,
		Data:    map[string]interface{}{"duration": duration.String()},
	}, nil
}

func (h *ShellHandler) After(ctx context.Context, task *domain.Task, result *TaskResult, data map[string]interface{}) error {
	if out, ok := data["output"].(string); ok && out != "" {
		h.logger.Info("shell task output",
			zap.Int64("task_id", task.ID),
			zap.String("output", out),
		)
	}

	if result.Success {
		h.observer.Send(events.NewEvent(
			events.EventTaskFinished,
			task.ID,
			statuses.StatusSuccess,
			map[string]interface{}{
				"interval_sec": task.IntervalSec,
			},
		))
	}

	return nil
}
