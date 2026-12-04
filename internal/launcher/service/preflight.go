package service

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/repository/pg/pool"
	kservice "github.com/kardianos/service"
)

func Preflight(ctx context.Context, checkAddr bool) (config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, fmt.Errorf("config: %w", err)
	}

	db, err := pool.NewConnectionPool(ctx, cfg.DB)
	if err != nil {
		return config.Config{}, fmt.Errorf("postgres: %w", err)
	}
	db.Close()

	if checkAddr {
		addr := cfg.Server.ListenAddr()
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return config.Config{}, fmt.Errorf("http listen %s: %w", addr, err)
		}
		_ = ln.Close()
	}
	return cfg, nil
}

func waitRunning(s kservice.Service, cfg config.Config) error {
	logsDir := cfg.Logger.Path
	if !filepath.IsAbs(logsDir) {
		logsDir = filepath.Join(cfg.AppDir, logsDir)
	}

	deadline := time.Now().Add(20 * time.Second)
	for {
		status, err := s.Status()
		if err != nil {
			return fmt.Errorf("query service status: %w", err)
		}
		switch status {
		case kservice.StatusRunning:
			return nil
		case kservice.StatusStopped:
			return fmt.Errorf("service died right after start, see runtime log in %s", logsDir)
		case kservice.StatusUnknown:
			return fmt.Errorf("service unknown after start, see runtime log in %s", logsDir)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("service did not reach running state in 20s, see runtime log in %s", logsDir)
		}
		time.Sleep(500 * time.Millisecond)
	}
}
