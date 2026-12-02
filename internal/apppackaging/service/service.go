//go:build service

package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fufikcfg/scheduler/internal/app"
	kservice "github.com/kardianos/service"
)

type program struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func (p *program) Start(s kservice.Service) error {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.done = make(chan struct{})

	go func() {
		defer close(p.done)
		if err := app.Run(ctx); err != nil {
			// stderr у службы никто не читает: дублируем в Windows Event Log.
			// Сама ошибка уже записана в logs/startup.log внутри app.Run.
			if eventLog, logErr := s.Logger(make(chan error, 1)); logErr == nil {
				_ = eventLog.Error(fmt.Sprintf("scheduler stopped with error: %v", err))
			}
			fmt.Fprintf(os.Stderr, "scheduler stopped with error: %v\n", err)
		}
	}()

	return nil
}

func (p *program) Stop(s kservice.Service) error {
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
	if handled, err := HandleCLI(os.Args[1:]); handled {
		return err
	}

	// Из консоли (Makefile.bat run) — обычный SIGINT, не обёртка службы.
	if kservice.Interactive() {
		return app.RunInteractive()
	}

	cfg, err := NewConfig()
	if err != nil {
		return err
	}

	s, err := kservice.New(&program{}, cfg)
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}

	if err := s.Run(); err != nil {
		return fmt.Errorf("run scheduler: %w", err)
	}
	return nil
}
