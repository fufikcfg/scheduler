package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type logKind string

const (
	kindAPI     logKind = "api"
	kindRuntime logKind = "runtime"
)

type rotatingFile struct {
	mu sync.Mutex

	dir     string
	appName string
	kind    logKind
	pid     int
	maxSize int64

	file *os.File
	size int64
	day  string
}

func newRotatingFile(dir, appName string, kind logKind, maxSize int64) (*rotatingFile, error) {
	r := &rotatingFile{
		dir:     dir,
		appName: appName,
		kind:    kind,
		pid:     os.Getpid(),
		maxSize: maxSize,
	}
	if err := r.rotate(time.Now()); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *rotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	day := now.Format("2006-01-02")
	needRotate := r.file == nil || day != r.day || (r.maxSize > 0 && r.size+int64(len(p)) > r.maxSize)
	if needRotate {
		if err := r.rotate(now); err != nil {
			return 0, err
		}
	}

	n, err := r.file.Write(p)
	r.size += int64(n)
	return n, err
}

func (r *rotatingFile) Sync() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return nil
	}
	return r.file.Sync()
}

func (r *rotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	return err
}

func (r *rotatingFile) rotate(now time.Time) error {
	if r.file != nil {
		_ = r.file.Close()
		r.file = nil
	}

	name := fmt.Sprintf("%s_%s_%d_%s.log", now.Format("2006-01-02_15-04-05"), r.appName, r.pid, r.kind)
	path := filepath.Join(r.dir, name)

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("open log file %s: %w", path, err)
	}

	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return fmt.Errorf("stat log file %s: %w", path, err)
	}

	r.file = file
	r.size = info.Size()
	r.day = now.Format("2006-01-02")
	return nil
}
