package cli

import "testing"

func TestParseMigrateArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		action  string
		version int64
	}{
		{name: "up", args: []string{"up"}, action: "up"},
		{name: "down", args: []string{"down"}, action: "down"},
		{name: "reset", args: []string{"reset"}, action: "reset"},
		{name: "refresh", args: []string{"refresh"}, action: "refresh"},
		{name: "status", args: []string{"status"}, action: "status"},
		{name: "version", args: []string{"version"}, action: "version"},
		{name: "up to", args: []string{"up-to", "20260804172809"}, action: "up-to", version: 20260804172809},
		{name: "down to zero", args: []string{"down-to", "0"}, action: "down-to"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			action, version, err := parseMigrateArgs(tt.args)
			if err != nil {
				t.Fatalf("parseMigrateArgs() error = %v", err)
			}
			if action != tt.action || version != tt.version {
				t.Fatalf("parseMigrateArgs() = (%q, %d), want (%q, %d)", action, version, tt.action, tt.version)
			}
		})
	}
}

func TestParseMigrateArgsRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	tests := [][]string{
		nil,
		{"unknown"},
		{"up", "extra"},
		{"down", "extra"},
		{"up-to"},
		{"up-to", "not-a-number"},
		{"up-to", "-1"},
		{"down-to", "1", "extra"},
	}

	for _, args := range tests {
		if _, _, err := parseMigrateArgs(args); err == nil {
			t.Errorf("parseMigrateArgs(%q) expected error", args)
		}
	}
}
