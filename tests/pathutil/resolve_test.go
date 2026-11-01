package pathutil_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/fufikcfg/scheduler/internal/utils/pathutil"
)

func TestResolveEmpty(t *testing.T) {
	if got := pathutil.Resolve("   ", "/app"); got != "" {
		t.Fatalf("Resolve blank = %q", got)
	}
}

func TestResolveUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix path rules")
	}

	base := "/opt/scheduler"
	tests := []struct {
		path string
		want string
	}{
		{path: "logs", want: filepath.Join(base, "logs")},
		{path: "/var/log/scheduler", want: "/var/log/scheduler"},
		{path: `C:\data\out`, want: filepath.Join(base, "data", "out")},
		{path: "C:", want: base},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := pathutil.Resolve(tt.path, base)
			if got != tt.want {
				t.Fatalf("Resolve(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
