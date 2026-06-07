package tmux

import "testing"

// goose CLI — tmux-layer detection tests.

func TestDetectToolFromCommand_Goose(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    string
	}{
		{"bare goose", "goose", "goose"},
		{"goose session", "goose session", "goose"},
		{"goose absolute path", "/usr/local/bin/goose", "goose"},
		{"goose home path", "/home/user/.local/bin/goose session", "goose"},
		{"uppercase binary", "GOOSE", "goose"},
		{"goose with resume args", "goose session --resume --name proj", "goose"},
		{"with env prefix", "GOOSE_MODE=auto goose session", "goose"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectToolFromCommand(tt.command); got != tt.want {
				t.Fatalf("detectToolFromCommand(%q) = %q, want %q", tt.command, got, tt.want)
			}
		})
	}
}

func TestDetectToolFromCommand_Goose_Negative(t *testing.T) {
	tests := []struct {
		name    string
		command string
	}{
		// Truly unrelated strings — strings.Contains fallback is intentionally
		// permissive (matches the copilot / hermes / crush precedent), so we
		// only guard against blatant false positives here.
		{"empty", ""},
		{"unrelated tool", "ls -la"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detectToolFromCommand(tt.command)
			if got == "goose" {
				t.Fatalf("detectToolFromCommand(%q) = %q, should NOT match goose", tt.command, got)
			}
		})
	}
}

func TestDetectToolFromContent_Goose(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"goose session banner", "starting goose session", "goose"},
		{"goose prompt", "( O>  goose> ", "goose"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectToolFromContent(tt.content); got != tt.want {
				t.Fatalf("detectToolFromContent(%q) = %q, want %q", tt.content, got, tt.want)
			}
		})
	}
}
