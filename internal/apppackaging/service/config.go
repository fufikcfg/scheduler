package service

import (
	"fmt"
	"os"

	"github.com/fufikcfg/scheduler/internal/bootstrap"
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
	workDir, err := bootstrap.ResolveWorkDir()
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

// Control handles install/uninstall/start/stop/restart without starting the app.
// Returns handled=true when args[0] is a service control command.
func Control(args []string) (handled bool, err error) {
	if len(args) == 0 {
		return false, nil
	}

	switch args[0] {
	case "install", "uninstall", "start", "stop", "restart":
	default:
		return false, nil
	}

	cfg, err := NewConfig()
	if err != nil {
		return true, err
	}

	s, err := kservice.New(&nopProgram{}, cfg)
	if err != nil {
		return true, fmt.Errorf("create service: %w", err)
	}

	if err := kservice.Control(s, args[0]); err != nil {
		return true, fmt.Errorf("service %s failed: %w (valid actions: %q)", args[0], err, kservice.ControlAction)
	}

	fmt.Fprintf(os.Stdout, "service %s ok\n", args[0])
	return true, nil
}
