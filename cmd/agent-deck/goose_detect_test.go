package main

import "testing"

// goose CLI support: `agent-deck add -c goose .` must set Instance.Tool =
// "goose" instead of falling back to "shell". This is the CLI-layer detection
// (not tmux's detectToolFromCommand) — it lives in main.go.

func TestDetectTool_Goose(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
		want string
	}{
		{"bare", "goose", "goose"},
		{"session subcommand", "goose session", "goose"},
		{"uppercase", "Goose", "goose"},
		{"with resume", "goose session --resume --name proj", "goose"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectTool(tt.cmd); got != tt.want {
				t.Errorf("detectTool(%q) = %q, want %q", tt.cmd, got, tt.want)
			}
		})
	}
}

func TestDetectTool_Goose_Negative(t *testing.T) {
	// Note: detectTool uses strings.Contains, so any string containing "goose"
	// will match. Only truly unrelated strings are tested here.
	tests := []struct {
		name string
		cmd  string
	}{
		{"empty string", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectTool(tt.cmd); got == "goose" {
				t.Errorf("detectTool(%q) = %q, should NOT match goose", tt.cmd, got)
			}
		})
	}
}
