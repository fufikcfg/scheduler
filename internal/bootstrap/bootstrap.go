package bootstrap

import (
	"os"
	"path/filepath"
)

func ResolveWorkDir() (string, error) {
	if cwd, err := os.Getwd(); err == nil {
		if hasSettings(cwd) {
			return cwd, nil
		}
	}

	exe, err := os.Executable()
	if err != nil {
		return os.Getwd()
	}

	exeDir := filepath.Dir(exe)
	if hasSettings(exeDir) {
		return exeDir, nil
	}

	parentDir := filepath.Clean(filepath.Join(exeDir, ".."))
	if hasSettings(parentDir) {
		return parentDir, nil
	}

	if cwd, err := os.Getwd(); err == nil {
		return cwd, nil
	}
	return exeDir, nil
}

func hasSettings(dir string) bool {
	for _, name := range []string{".env", "settings.xml", filepath.Join("settings", "settings.xml")} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
}
