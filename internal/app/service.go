//go:build service

package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fufikcfg/scheduler/internal/bootstrap"
	"github.com/kardianos/service"
)

type program struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func (p *program) Start(s service.Service) error {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.done = make(chan struct{})

	go func() {
		defer close(p.done)
		if err := Run(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "scheduler stopped with error: %v\n", err)
		}
	}()

	return nil
}

func (p *program) Stop(s service.Service) error {
	if p.cancel != nil {
		p.cancel()
	}
	if p.done == nil {
		return nil
	}

	select {
	case <-p.done:
	case <-time.After(35 * time.Second):
	}
	return nil
}

func Main() error {
	workDir, err := bootstrap.ResolveWorkDir()
	if err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}

	s, err := service.New(&program{}, &service.Config{
		Name:             "scheduler",
		DisplayName:      "Scheduler",
		Description:      "Task scheduler service",
		WorkingDirectory: workDir,
	})
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install", "uninstall", "start", "stop", "restart":
			if err := service.Control(s, os.Args[1]); err != nil {
				return fmt.Errorf("service %s failed: %w (valid actions: %q)", os.Args[1], err, service.ControlAction)
			}
			fmt.Printf("service %s ok\n", os.Args[1])
			return nil
		}
	}

	if err := s.Run(); err != nil {
		return fmt.Errorf("run scheduler: %w", err)
	}
	return nil
}
