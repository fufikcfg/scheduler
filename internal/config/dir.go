package config

import (
	"os"
	"path/filepath"
)

// ResolveAppDir возвращает каталог приложения: первый из cwd, каталога
// бинарника и его родителя, где лежит .env, settings.xml или settings/settings.xml.
// Если ни в одном каталоге настроек нет, возвращается cwd.
func ResolveAppDir() (string, error) {
	var candidates []string
	cwd, cwdErr := os.Getwd()
	if cwdErr == nil {
		candidates = append(candidates, cwd)
	}

	exe, exeErr := os.Executable()
	var exeDir string
	if exeErr == nil {
		exeDir = filepath.Dir(exe)
		parent := filepath.Clean(filepath.Join(exeDir, ".."))
		candidates = append(candidates, exeDir, parent)
	}

	for _, dir := range candidates {
		if hasSettings(dir) {
			return dir, nil
		}
	}

	if cwdErr == nil {
		return cwd, nil
	}
	if exeDir != "" {
		return exeDir, nil
	}
	return "", cwdErr
}

func hasSettings(dir string) bool {
	for _, name := range []string{".env", "settings.xml", filepath.Join("settings", "settings.xml")} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func settingsXMLPath(dir string) string {
	for _, name := range []string{"settings.xml", filepath.Join("settings", "settings.xml")} {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}
