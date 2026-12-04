package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/viperr"
	kservice "github.com/kardianos/service"
)

const (
	Name        = "Scheduler Service"
	DisplayName = "Scheduler Service"
	Description = "Task scheduler service"
)

type nopProgram struct{}

func (p *nopProgram) Start(s kservice.Service) error { return nil }
func (p *nopProgram) Stop(s kservice.Service) error  { return nil }

func NewConfig() (*kservice.Config, error) {
	workDir, err := viperr.ResolveAppDir()
	if err != nil {
		return nil, fmt.Errorf("resolve working directory: %w", err)
	}

	return &kservice.Config{
		Name:             Name,
		DisplayName:      DisplayName,
		Description:      Description,
		WorkingDirectory: workDir,
	}, nil
}

func Control(args []string) (handled bool, err error) {
	if len(args) == 0 {
		return false, nil
	}

	switch args[0] {
	case "install", "uninstall", "start", "stop", "restart":
	default:
		return false, nil
	}

	action := args[0]
	starts := action == "start" || action == "restart"

	var appCfg config.Config
	if starts {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()

		appCfg, err = Preflight(ctx, action == "start")
		if err != nil {
			return true, fmt.Errorf("preflight failed: %w", err)
		}
		if _, err := fmt.Fprintln(os.Stdout, "preflight ok"); err != nil {
			return true, err
		}
	}

	cfg, err := NewConfig()
	if err != nil {
		return true, err
	}

	s, err := kservice.New(&nopProgram{}, cfg)
	if err != nil {
		return true, fmt.Errorf("create service: %w", err)
	}

	if err := kservice.Control(s, action); err != nil {
		return true, fmt.Errorf("service %s failed: %w (valid actions: %q)", action, err, kservice.ControlAction)
	}

	if starts {
		if err := waitRunning(s, appCfg); err != nil {
			return true, err
		}
	}

	if _, err := fmt.Fprintf(os.Stdout, "service %s ok\n", action); err != nil {
		return true, err
	}
	return true, nil
}
