//go:build service

package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fufikcfg/scheduler/internal/app"
	"github.com/fufikcfg/scheduler/internal/config"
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
	case <-time.After(stopTimeout()):
	}
	return nil
}

// stopTimeout — та же производная от конфига, что и у binary-режима
// (app.GracefulStopTimeout). Конфиг уже читался на Start; если повторное
// чтение не удалось, ждём дефолтный потолок (30s HTTP + 30s grace + 5s).
func stopTimeout() time.Duration {
	cfg, err := config.Load()
	if err != nil {
		return 65 * time.Second
	}
	return app.GracefulStopTimeout(cfg)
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
	// Windows SCM запускает службу из C:\Windows\System32 и не применяет
	// WorkingDirectory из конфига kardianos/service. Переключаемся явно,
	// чтобы относительные пути shell-задач разрешались от каталога сборки.
	if cfg.WorkingDirectory != "" {
		if err := os.Chdir(cfg.WorkingDirectory); err != nil {
			return fmt.Errorf("set working directory %q: %w", cfg.WorkingDirectory, err)
		}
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
