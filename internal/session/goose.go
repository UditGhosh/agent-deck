package session

import (
	"strings"
)

// goose adapter.
//
// goose (github.com/aaif-goose/goose, Agentic AI Foundation) is an interactive
// terminal AI agent. The goose CLI is a single binary whose interactive TUI is
// launched via the `session` subcommand:
//
//	goose session                                # interactive TUI (fresh)
//	goose session --resume                       # resume most recent session
//	goose session --resume --name <name>         # resume a named session
//	goose session --resume --session-id <id>     # resume a specific session
//	goose session --resume --fork                # fork + resume
//
// agent-deck integrates goose at the same level as crush/copilot/cursor: launch
// the TUI in a tmux pane with optional env_file sourcing and an optional command
// override (e.g., for a wrapper script). Per-session resume flows through
// GooseOptions (ToolOptionsJSON).
//
// Unlike most agents, `goose session` has no --model/--provider/--yolo flags;
// model, provider, and permission mode are env/config-driven. agent-deck injects
// GOOSE_MODEL / GOOSE_PROVIDER / GOOSE_MODE as env-var prefixes before the
// command (mirroring how Codex prepends CODEX_HOME), driven by [goose] config
// and per-session GooseOptions.
//
// Status detection: process-alive/dead plus the generic prompt detector at this
// stage (see internal/tmux). Content-sniffing patterns can be refined once
// goose's TUI strings stabilise.

// GetGooseCommand returns the configured goose command/alias.
// Prefers the user config override, falls back to the bare binary name.
func GetGooseCommand() string {
	userConfig, _ := LoadUserConfig()
	if userConfig != nil && strings.TrimSpace(userConfig.Goose.Command) != "" {
		return strings.TrimSpace(userConfig.Goose.Command)
	}
	return "goose"
}

// gooseEnvPrefix builds the `KEY=value ` prefix injecting GOOSE_MODE / GOOSE_MODEL
// / GOOSE_PROVIDER from config, with the per-session AutoMode override applied.
// Returns "" when nothing needs injecting.
func gooseEnvPrefix(config *UserConfig, opts *GooseOptions) string {
	if config == nil {
		return ""
	}

	auto := config.Goose.AutoMode
	if opts != nil && opts.AutoMode != nil {
		auto = *opts.AutoMode
	}

	var parts []string
	if auto {
		parts = append(parts, "GOOSE_MODE=auto")
	}
	if m := strings.TrimSpace(config.Goose.DefaultModel); m != "" {
		parts = append(parts, "GOOSE_MODEL="+m)
	}
	if p := strings.TrimSpace(config.Goose.DefaultProvider); p != "" {
		parts = append(parts, "GOOSE_PROVIDER="+p)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ") + " "
}

// buildGooseCommand builds the launch command for goose.
// Applies env sourcing, command override, env-var injection, and any per-session
// resume flags. If baseCommand differs from the bare tool name "goose", it is
// treated as a user-supplied passthrough command and returned without flag
// injection — matching the buildCrushCommand pattern.
func (i *Instance) buildGooseCommand(baseCommand string) string {
	if i.Tool != "goose" {
		return baseCommand
	}

	envPrefix := i.buildEnvSourceCommand()

	// Passthrough: custom command from CLI (not the bare name)
	trimmed := strings.TrimSpace(baseCommand)
	if trimmed != "" && trimmed != "goose" {
		return envPrefix + trimmed
	}

	config, _ := LoadUserConfig()

	// Per-session options (resume flags + AutoMode override).
	var opts *GooseOptions
	if len(i.ToolOptionsJSON) > 0 {
		if parsed, err := UnmarshalGooseOptions(i.ToolOptionsJSON); err == nil {
			opts = parsed
		}
	}

	cmd := GetGooseCommand() + " session"
	if opts != nil {
		if args := opts.ToArgs(); len(args) > 0 {
			cmd += " " + strings.Join(args, " ")
		}
	}

	return envPrefix + gooseEnvPrefix(config, opts) + cmd
}
