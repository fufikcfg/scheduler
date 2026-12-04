package executor

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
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

type ShellExecutor struct {
	limits Limits
}

// NewShellExecutor создаёт исполнитель. Необязательный аргумент —
// ограничения из APP_EXECUTORS_ALLOWED (executor.Limits); без аргумента
// или с нулевым значением ограничений нет.
func NewShellExecutor(limits ...Limits) *ShellExecutor {
	h := &ShellExecutor{}
	if len(limits) > 0 {
		h.limits = limits[0]
	}
	return h
}

func (h *ShellExecutor) ValidateConfig(config *string) error {
	cfg, err := parseShellConfig(config)
	if err != nil {
		return err
	}
	return h.limits.validateShellConfig(cfg)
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

func (h *ShellExecutor) Execute(ctx context.Context, task domain.Task) (Result, error) {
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
	var output cappedBuffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	start := time.Now()
	err = cmd.Run()
	duration := time.Since(start)

	result := Result{
		Output: output.String(),
		Meta:   map[string]any{"duration": duration.String()},
	}

	if err != nil {
		return result, fmt.Errorf("exit error: %w", err)
	}
	return result, nil
}

// shellOutputLimit ограничивает вывод shell-задачи, попадающий в лог и событие.
const shellOutputLimit = 64 << 10

// cappedBuffer собирает stdout/stderr процесса, не превышая лимит в памяти;
// хвост сверх лимита отбрасывается, а в String добавляется пометка.
type cappedBuffer struct {
	buf       []byte
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if rest := shellOutputLimit - len(b.buf); rest > 0 {
		if len(p) > rest {
			b.buf = append(b.buf, p[:rest]...)
			b.truncated = true
		} else {
			b.buf = append(b.buf, p...)
		}
	} else {
		b.truncated = true
	}
	return len(p), nil
}

func (b *cappedBuffer) String() string {
	// Windows-команды часто пишут stderr в CP866/CP1251. Заменяем битые
	// последовательности, чтобы zap и PostgreSQL UTF-8 не отбрасывали результат.
	output := strings.ToValidUTF8(string(b.buf), "\uFFFD")
	if b.truncated {
		return output + "...(truncated)"
	}
	return output
}
