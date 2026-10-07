package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fufikcfg/scheduler/internal/dotenv"
)

func LoadEnv() error {
	if _, err := dotenv.LoadFromCandidates(dotenv.Candidates()...); err != nil {
		return fmt.Errorf("load env: %w", err)
	}
	return nil
}

func ResolveWorkDir() (string, error) {
	if cwd, err := os.Getwd(); err == nil {
		if _, err := os.Stat(filepath.Join(cwd, ".env")); err == nil {
			return cwd, nil
		}
	}

	exe, err := os.Executable()
	if err != nil {
		return os.Getwd()
	}

	exeDir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(exeDir, ".env")); err == nil {
		return exeDir, nil
	}

	parentDir := filepath.Clean(filepath.Join(exeDir, ".."))
	if _, err := os.Stat(filepath.Join(parentDir, ".env")); err == nil {
		return parentDir, nil
	}

	if cwd, err := os.Getwd(); err == nil {
		return cwd, nil
	}
	return exeDir, nil
}
