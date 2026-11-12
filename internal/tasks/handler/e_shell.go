package handler

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type ShellConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	WorkDir string   `json:"work_dir,omitempty"`
	Timeout int      `json:"timeout_seconds,omitempty"`
}

type ShellHandler struct{}

func NewShellHandler() *ShellHandler {
	return &ShellHandler{}
}

func (h *ShellHandler) ValidateConfig(config *string) error {
	_, err := parseShellConfig(config)
	return err
}

func parseShellConfig(config *string) (ShellConfig, error) {
	var cfg ShellConfig
	if err := decodeJSONConfig(config, &cfg); err != nil {
		return ShellConfig{}, apperr.NewValidationError(apperr.FieldError{
			Name:    "config",
			Message: fmt.Sprintf("shell %s", err.Error()),
		})
	}
	if cfg.Command == "" {
		return ShellConfig{}, apperr.NewValidationError(apperr.FieldError{
			Name:    "config.command",
			Message: "shell config.command is required",
		})
	}
	if cfg.Timeout < 0 {
		return ShellConfig{}, apperr.NewValidationError(apperr.FieldError{
			Name:    "config.timeout_seconds",
			Message: "shell config.timeout_seconds must be >= 0",
		})
	}
	return cfg, nil
}

func (h *ShellHandler) Execute(ctx context.Context, task domain.Task) (Result, error) {
	cfg, err := parseShellConfig(task.Config)
	if err != nil {
		return Result{}, fmt.Errorf("task %d: %w", task.ID, err)
	}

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

	result := Result{
		Output: string(output),
		Meta:   map[string]any{"duration": duration.String()},
	}

	if err != nil {
		return result, fmt.Errorf("exit error: %w", err)
	}
	return result, nil
}
