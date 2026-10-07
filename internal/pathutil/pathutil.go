package pathutil

import (
	"path/filepath"
	"runtime"
	"strings"
)

// Resolve converts a Linux/Windows-style path to the current OS and, when needed,
// resolves it against baseDir (directory of the app / .env).
//
// Examples on Windows:
//
//	/out/runtime      -> {baseDir}\out\runtime
//	out/runtime       -> {baseDir}\out\runtime
//	C:\logs\app       -> C:\logs\app
//
// Examples on Unix:
//
//	out\runtime       -> {baseDir}/out/runtime
//	C:\logs\app       -> {baseDir}/logs/app
//	/var/log/app      -> /var/log/app
func Resolve(path, baseDir string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return path
	}

	if runtime.GOOS == "windows" {
		return resolveWindows(path, baseDir)
	}
	return resolveUnix(path, baseDir)
}

func resolveWindows(path, baseDir string) string {
	slashPath := filepath.ToSlash(path)

	if strings.HasPrefix(slashPath, "/") && !strings.HasPrefix(slashPath, "//") {
		rel := strings.TrimPrefix(slashPath, "/")
		return filepath.Join(baseDir, filepath.FromSlash(rel))
	}

	converted := filepath.FromSlash(slashPath)
	if filepath.IsAbs(converted) {
		return converted
	}
	return filepath.Join(baseDir, converted)
}

func resolveUnix(path, baseDir string) string {
	normalized := filepath.ToSlash(strings.ReplaceAll(path, `\`, "/"))

	if len(normalized) >= 2 && normalized[1] == ':' {
		rel := strings.TrimPrefix(normalized[2:], "/")
		if rel == "" {
			return baseDir
		}
		return filepath.Join(baseDir, rel)
	}

	if filepath.IsAbs(normalized) {
		return normalized
	}
	return filepath.Join(baseDir, normalized)
}
