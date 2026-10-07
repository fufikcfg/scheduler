package handler

import (
	"context"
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

func (h *ShellHandler) ValidateConfig(config *string) error {
	cfg, err := parseShellConfig(config)
	if err != nil {
		return err
	}
	if cfg.Command == "" {
		return fmt.Errorf("shell config.command is required")
	}
	if cfg.Timeout < 0 {
		return fmt.Errorf("shell config.timeout_seconds must be >= 0")
	}
	return nil
}

func parseShellConfig(config *string) (ShellConfig, error) {
	var cfg ShellConfig
	if err := decodeJSONConfig(config, &cfg); err != nil {
		return ShellConfig{}, fmt.Errorf("shell %w", err)
	}
	return cfg, nil
}

func (h *ShellHandler) Before(ctx context.Context, task *domain.Task, data map[string]any) error {
	cfg, err := parseShellConfig(task.Config)
	if err != nil {
		return fmt.Errorf("task %d: %w", task.ID, err)
	}
	if cfg.Command == "" {
		return fmt.Errorf("task %d: command is empty", task.ID)
	}

	data["config"] = &cfg

	h.observer.Send(events.NewEvent(
		events.EventTaskStarted,
		task.ID,
		statuses.StatusRunning,
		map[string]any{
			"worker_id": data["worker_id"],
		},
	))

	return nil
}

func (h *ShellHandler) Execute(ctx context.Context, task *domain.Task, data map[string]any) (*TaskExecution, error) {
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
	detachCmdFromConsole(cmd)

	start := time.Now()
	output, err := cmd.CombinedOutput()
	duration := time.Since(start)

	data["output"] = string(output)

	if err != nil {
		execErr := fmt.Errorf("exit error: %w", err)
		h.observer.Send(events.NewEvent(
			events.EventTaskFailed,
			task.ID,
			statuses.StatusFailed,
			map[string]any{
				"error":        execErr,
				"interval_sec": task.IntervalSec,
			},
		))

		return NewFailedExecution(execErr), nil
	}

	return NewSuccessExecution(map[string]any{"duration": duration.String()}), nil
}

func (h *ShellHandler) After(ctx context.Context, task *domain.Task, result *TaskExecution, data map[string]any) error {
	if out, ok := data["output"].(string); ok && out != "" {
		h.logger.Info("shell task output",
			zap.Int64("task_id", task.ID),
			zap.String("output", out),
		)
	}

	if result.OK() {
		h.observer.Send(events.NewEvent(
			events.EventTaskFinished,
			task.ID,
			statuses.StatusSuccess,
			map[string]any{
				"interval_sec": task.IntervalSec,
			},
		))
	}

	return nil
}
