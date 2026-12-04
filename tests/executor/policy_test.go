package executor_test

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/fufikcfg/scheduler/internal/tasks/executor"
)

func TestParseExecutorsPolicy(t *testing.T) {
	absDir := t.TempDir()

	tests := []struct {
		name    string
		raw     string
		wantSet bool
		wantErr string
	}{
		{name: "empty is unset", raw: "", wantSet: false},
		{name: "blank is unset", raw: "  \n ", wantSet: false},
		{name: "empty object is set", raw: `{}`, wantSet: true},
		{name: "null is set", raw: `null`, wantSet: true},
		{name: "type without limits", raw: `{"http":{}}`, wantSet: true},
		{name: "type with limits", raw: `{"shell":{"command":["php","php.exe"],"work_dir":["` + jsonPath(absDir) + `"]}}`, wantSet: true},
		{name: "not json", raw: `{`, wantSet: true, wantErr: "invalid JSON"},
		{name: "not an object", raw: `["shell"]`, wantSet: true, wantErr: "invalid JSON"},
		{name: "trailing value", raw: `{"http":{}} {"shell":{}}`, wantSet: true, wantErr: "single JSON object"},
		{name: "unknown limit field", raw: `{"shell":{"args":["x"]}}`, wantSet: true, wantErr: "invalid JSON"},
		{name: "blank type name", raw: `{" ":{}}`, wantSet: true, wantErr: "must not be blank"},
		{name: "blank command entry", raw: `{"shell":{"command":[" "]}}`, wantSet: true, wantErr: "command entry #0 is blank"},
		{name: "blank work_dir entry", raw: `{"shell":{"work_dir":[""]}}`, wantSet: true, wantErr: "work_dir entry #0 is blank"},
		{name: "relative work_dir entry", raw: `{"shell":{"work_dir":["jobs"]}}`, wantSet: true, wantErr: "must be an absolute path"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, set, err := executor.ParseExecutorsPolicy(tt.raw)
			if set != tt.wantSet {
				t.Fatalf("set = %v, want %v", set, tt.wantSet)
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			_ = policy
		})
	}
}

func TestExecutorsPolicyLookup(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		taskType   string
		wantOK     bool
		wantLimits bool // ожидаются непустые ограничения
	}{
		{name: "unset denies nothing but reports unset", raw: ``, taskType: "shell", wantOK: false},
		{name: "empty object allows any type", raw: `{}`, taskType: "shell", wantOK: true},
		{name: "empty object allows unknown type", raw: `{}`, taskType: "future-type", wantOK: true},
		{name: "listed type allowed", raw: `{"http":{}}`, taskType: "http", wantOK: true},
		{name: "unlisted type denied", raw: `{"http":{}}`, taskType: "shell", wantOK: false},
		{name: "limits returned", raw: `{"shell":{"command":["php"]}}`, taskType: "shell", wantOK: true, wantLimits: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, set, err := executor.ParseExecutorsPolicy(tt.raw)
			if err != nil {
				t.Fatalf("parse err = %v", err)
			}
			if !set && tt.raw != "" {
				t.Fatalf("set = false for non-empty raw")
			}
			limits, ok := policy.Lookup(tt.taskType)
			if ok != tt.wantOK {
				t.Fatalf("Lookup(%q) ok = %v, want %v", tt.taskType, ok, tt.wantOK)
			}
			if tt.wantLimits && len(limits.Command) == 0 {
				t.Fatalf("Lookup(%q) returned empty limits, want command list", tt.taskType)
			}
		})
	}
}

func TestShellValidateConfigCommandLimits(t *testing.T) {
	limits := executor.Limits{Command: []string{"php", "php.exe"}}
	h := executor.NewShellExecutor(limits)

	tests := []struct {
		name    string
		raw     string
		wantErr string
	}{
		{name: "allowed command", raw: `{"command":"php"}`},
		{name: "allowed by basename", raw: `{"command":"` + jsonPath(filepath.Join("dir", "php.exe")) + `"}`},
		{name: "denied command", raw: `{"command":"composer"}`, wantErr: "config.command"},
		{name: "denied reports value", raw: `{"command":"composer"}`, wantErr: `"composer"`},
	}
	if runtime.GOOS == "windows" {
		tests = append(tests,
			struct {
				name    string
				raw     string
				wantErr string
			}{name: "windows case-insensitive", raw: `{"command":"PHP.EXE"}`},
		)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertErr(t, h.ValidateConfig(ptr(tt.raw)), tt.wantErr)
		})
	}
}

func TestShellValidateConfigNoLimits(t *testing.T) {
	h := executor.NewShellExecutor() // без аргумента — как раньше, без ограничений

	assertErr(t, h.ValidateConfig(ptr(`{"command":"anything","work_dir":"/anywhere"}`)), "")
	assertErr(t, h.ValidateConfig(ptr(`{"command":"anything"}`)), "")

	hEmpty := executor.NewShellExecutor(executor.Limits{})
	assertErr(t, hEmpty.ValidateConfig(ptr(`{"command":"anything","work_dir":"/anywhere"}`)), "")
}

func TestShellValidateConfigWorkDirLimits(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "jobs", "daily")
	sibling := root + "2" // ловушка общего префикса: root2 не внутри root
	outside := t.TempDir()

	limits := executor.Limits{WorkDir: []string{root}}
	h := executor.NewShellExecutor(limits)

	tests := []struct {
		name    string
		raw     string
		wantErr string
	}{
		{name: "root itself allowed", raw: `{"command":"php","work_dir":"` + jsonPath(root) + `"}`},
		{name: "nested dir allowed", raw: `{"command":"php","work_dir":"` + jsonPath(inside) + `"}`},
		{name: "missing work_dir denied", raw: `{"command":"php"}`, wantErr: "config.work_dir"},
		{name: "relative work_dir denied", raw: `{"command":"php","work_dir":"jobs"}`, wantErr: "absolute path"},
		{name: "prefix sibling denied", raw: `{"command":"php","work_dir":"` + jsonPath(sibling) + `"}`, wantErr: "outside the directories"},
		{name: "other root denied", raw: `{"command":"php","work_dir":"` + jsonPath(outside) + `"}`, wantErr: "outside the directories"},
		{name: "dotdot escape denied", raw: `{"command":"php","work_dir":"` + jsonPath(filepath.Join(root, "..")) + `"}`, wantErr: "outside the directories"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertErr(t, h.ValidateConfig(ptr(tt.raw)), tt.wantErr)
		})
	}
}

func TestShellValidateConfigWorkDirMultipleRoots(t *testing.T) {
	rootA := t.TempDir()
	rootB := t.TempDir()
	h := executor.NewShellExecutor(executor.Limits{WorkDir: []string{rootA, rootB}})

	assertErr(t, h.ValidateConfig(ptr(`{"command":"php","work_dir":"`+jsonPath(rootB)+`"}`)), "")
}

// jsonPath экранирует путь для вставки в JSON-строку (обратные слэши Windows).
func jsonPath(p string) string {
	return strings.ReplaceAll(p, `\`, `\\`)
}
