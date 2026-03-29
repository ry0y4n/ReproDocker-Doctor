package cli

import (
	"testing"
)

func TestParseBuildArgs(t *testing.T) {
	tests := []struct {
		input []string
		want  map[string]string
	}{
		{nil, map[string]string{}},
		{[]string{"FOO=bar"}, map[string]string{"FOO": "bar"}},
		{[]string{"A=1", "B=2"}, map[string]string{"A": "1", "B": "2"}},
		{[]string{"PATH=/usr/bin:/bin"}, map[string]string{"PATH": "/usr/bin:/bin"}},
		{[]string{"NOEQUALS"}, map[string]string{}},
	}

	for _, tt := range tests {
		got := parseBuildArgs(tt.input)
		if len(got) != len(tt.want) {
			t.Errorf("parseBuildArgs(%v) len = %d, want %d", tt.input, len(got), len(tt.want))
			continue
		}
		for k, v := range tt.want {
			if got[k] != v {
				t.Errorf("parseBuildArgs(%v)[%q] = %q, want %q", tt.input, k, got[k], v)
			}
		}
	}
}

func TestSplitFirst(t *testing.T) {
	tests := []struct {
		input string
		sep   string
		want  []string
	}{
		{"FOO=bar", "=", []string{"FOO", "bar"}},
		{"FOO=bar=baz", "=", []string{"FOO", "bar=baz"}},
		{"NOSEP", "=", []string{"NOSEP"}},
	}

	for _, tt := range tests {
		got := splitFirst(tt.input, tt.sep)
		if len(got) != len(tt.want) {
			t.Errorf("splitFirst(%q, %q) len = %d, want %d", tt.input, tt.sep, len(got), len(tt.want))
			continue
		}
		for i := range tt.want {
			if got[i] != tt.want[i] {
				t.Errorf("splitFirst(%q, %q)[%d] = %q, want %q", tt.input, tt.sep, i, got[i], tt.want[i])
			}
		}
	}
}

func TestVersionCommand(t *testing.T) {
	if version == "" {
		t.Error("version should not be empty")
	}
}

func TestRootCommand(t *testing.T) {
	// Verify commands are registered
	cmds := rootCmd.Commands()
	names := make(map[string]bool)
	for _, cmd := range cmds {
		names[cmd.Name()] = true
	}

	required := []string{"version", "run", "diff", "badge"}
	for _, name := range required {
		if !names[name] {
			t.Errorf("expected command %q to be registered", name)
		}
	}
}
