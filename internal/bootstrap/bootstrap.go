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
	workDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	exe, err := os.Executable()
	if err != nil {
		return workDir, nil
	}

	exeDir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(exeDir, ".env")); err == nil {
		return exeDir, nil
	}

	parentDir := filepath.Clean(filepath.Join(exeDir, ".."))
	if _, err := os.Stat(filepath.Join(parentDir, ".env")); err == nil {
		return parentDir, nil
	}

	return exeDir, nil
}
