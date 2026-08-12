package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"go.uber.org/zap"
)

type ShellConfig struct {
	Command string   `json:"command"`                   // bash, sh, python3
	Args    []string `json:"args"`                      // аргументы, например ["-c", "echo hi"]
	WorkDir string   `json:"work_dir,omitempty"`        // рабочая директория
	Timeout int      `json:"timeout_seconds,omitempty"` // таймаут, по умолчанию 30 сек
}

type ShellHandler struct {
	logger *logger.Logger
}

func NewShellHandler(log *logger.Logger) *ShellHandler {
	return &ShellHandler{logger: log}
}

func (h *ShellHandler) Before(ctx context.Context, task *domain.Task, data map[string]any) error {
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
		return &TaskResult{
			Success: false,
			Error:   fmt.Errorf("exit error: %w", err),
		}, nil
	}

	return &TaskResult{
		Success: true,
		Data:    map[string]any{"duration": duration.String()},
	}, nil
}

func (h *ShellHandler) After(ctx context.Context, task *domain.Task, result *TaskResult, data map[string]interface{}) error {
	if out, ok := data["output"].(string); ok && out != "" {
		h.logger.Info("shell task output",
			zap.Int64("task_id", task.ID),
			zap.String("output", out),
		)
	}
	return nil
}
