package session

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// goose CLI support (Agentic AI Foundation).
// These tests define the Tool="goose" contract: options marshalling, ToArgs for
// resume/fork, env-var injection (GOOSE_MODE/MODEL/PROVIDER), the factory from
// config, and the basic identity gates (icon, IsClaudeCompatible, builtin-name
// filter).
//
// Binary: `goose`. Interactive TUI launched via `goose session`.
// `goose session` has no --model/--provider/--yolo flags; those are env/config
// driven, so agent-deck injects them as env-var prefixes.

func TestGooseOptions_ToolName(t *testing.T) {
	opts := &GooseOptions{}
	if got := opts.ToolName(); got != "goose" {
		t.Errorf("GooseOptions.ToolName() = %q, want %q", got, "goose")
	}
}

func TestGooseOptions_ToArgs(t *testing.T) {
	tests := []struct {
		name     string
		opts     GooseOptions
		expected []string
	}{
		{
			name:     "default - no args",
			opts:     GooseOptions{},
			expected: nil,
		},
		{
			name:     "resume by id",
			opts:     GooseOptions{ResumeSessionID: "20250325_200615"},
			expected: []string{"--resume", "--session-id", "20250325_200615"},
		},
		{
			name:     "resume by name",
			opts:     GooseOptions{ResumeName: "project-x"},
			expected: []string{"--resume", "--name", "project-x"},
		},
		{
			name:     "continue last",
			opts:     GooseOptions{ContinueLast: true},
			expected: []string{"--resume"},
		},
		{
			name:     "id wins over name",
			opts:     GooseOptions{ResumeSessionID: "id1", ResumeName: "named"},
			expected: []string{"--resume", "--session-id", "id1"},
		},
		{
			name:     "fork with resume id",
			opts:     GooseOptions{ResumeSessionID: "id1", Fork: true},
			expected: []string{"--resume", "--session-id", "id1", "--fork"},
		},
		{
			name:     "fork without resume is dropped",
			opts:     GooseOptions{Fork: true},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.opts.ToArgs()
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("ToArgs() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewGooseOptions_Defaults(t *testing.T) {
	opts := NewGooseOptions(nil)
	if opts == nil {
		t.Fatal("NewGooseOptions(nil) returned nil")
	}
	if opts.AutoMode != nil {
		t.Errorf("default AutoMode = %v, want nil", opts.AutoMode)
	}
}

func TestNewGooseOptions_WithAutoModeConfig(t *testing.T) {
	cfg := &UserConfig{Goose: GooseSettings{AutoMode: true}}
	opts := NewGooseOptions(cfg)
	if opts == nil {
		t.Fatal("NewGooseOptions returned nil")
	}
	if opts.AutoMode == nil || !*opts.AutoMode {
		t.Errorf("AutoMode = %v, want true", opts.AutoMode)
	}
}

func TestGooseOptions_MarshalUnmarshalRoundtrip(t *testing.T) {
	auto := true
	orig := &GooseOptions{AutoMode: &auto, ResumeSessionID: "sess-42", Fork: true}

	data, err := MarshalToolOptions(orig)
	if err != nil {
		t.Fatalf("MarshalToolOptions: %v", err)
	}

	var wrapper ToolOptionsWrapper
	if err := json.Unmarshal(data, &wrapper); err != nil {
		t.Fatalf("unmarshal wrapper: %v", err)
	}
	if wrapper.Tool != "goose" {
		t.Errorf("wrapper.Tool = %q, want %q", wrapper.Tool, "goose")
	}

	got, err := UnmarshalGooseOptions(data)
	if err != nil {
		t.Fatalf("UnmarshalGooseOptions: %v", err)
	}
	if got == nil {
		t.Fatal("UnmarshalGooseOptions returned nil")
	}
	if got.AutoMode == nil || !*got.AutoMode {
		t.Errorf("roundtrip AutoMode = %v, want true", got.AutoMode)
	}
	if got.ResumeSessionID != "sess-42" {
		t.Errorf("roundtrip ResumeSessionID = %q, want %q", got.ResumeSessionID, "sess-42")
	}
	if !got.Fork {
		t.Errorf("roundtrip Fork = %v, want true", got.Fork)
	}
}

func TestUnmarshalGooseOptions_WrongTool(t *testing.T) {
	raw := json.RawMessage(`{"tool":"codex","options":{}}`)
	got, err := UnmarshalGooseOptions(raw)
	if err != nil {
		t.Fatalf("UnmarshalGooseOptions: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for wrong tool, got %+v", got)
	}
}

func TestIsClaudeCompatible_GooseNotCompatible(t *testing.T) {
	if IsClaudeCompatible("goose") {
		t.Error("IsClaudeCompatible(\"goose\") must be false")
	}
}

func TestGetToolIcon_Goose(t *testing.T) {
	icon := GetToolIcon("goose")
	if icon == "" {
		t.Error("GetToolIcon(\"goose\") returned empty")
	}
	if icon == GetToolIcon("shell") {
		t.Errorf("GetToolIcon(\"goose\") = %q equals shell fallback (want a distinct icon)", icon)
	}
}

func TestGetCustomToolNames_GooseIsBuiltin(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()

	userConfigCache = &UserConfig{
		Tools: map[string]ToolDef{
			"goose":      {Command: "goose"},
			"my-wrapper": {Command: "claude"},
		},
	}

	names := GetCustomToolNames()
	for _, n := range names {
		if n == "goose" {
			t.Errorf("GetCustomToolNames() returned %q as custom; goose is built-in", n)
		}
	}
}

func TestNewInstanceWithTool_Goose(t *testing.T) {
	inst := NewInstanceWithTool("goose-test", "/tmp/goose-test-proj", "goose")
	if inst == nil {
		t.Fatal("NewInstanceWithTool returned nil")
	}
	if inst.Tool != "goose" {
		t.Errorf("inst.Tool = %q, want %q", inst.Tool, "goose")
	}
}

func TestGetGooseCommand_Override(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	userConfigCache = &UserConfig{Goose: GooseSettings{Command: "/opt/goose"}}

	if got := GetGooseCommand(); got != "/opt/goose" {
		t.Errorf("GetGooseCommand() = %q, want %q", got, "/opt/goose")
	}
}

func TestBuildGooseCommand_BareName(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	userConfigCache = &UserConfig{}

	inst := &Instance{Tool: "goose"}
	cmd := inst.buildGooseCommand("goose")
	if !endsWith(cmd, "goose session") {
		t.Errorf("buildGooseCommand(\"goose\") = %q, want suffix %q", cmd, "goose session")
	}
}

func TestBuildGooseCommand_AutoModeFromConfig(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	userConfigCache = &UserConfig{Goose: GooseSettings{AutoMode: true}}

	inst := &Instance{Tool: "goose"}
	cmd := inst.buildGooseCommand("goose")
	if !strings.Contains(cmd, "GOOSE_MODE=auto ") {
		t.Errorf("buildGooseCommand() = %q, want to contain %q", cmd, "GOOSE_MODE=auto ")
	}
	if !endsWith(cmd, "goose session") {
		t.Errorf("buildGooseCommand() = %q, want suffix %q", cmd, "goose session")
	}
}

func TestBuildGooseCommand_ModelAndProviderInjection(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	userConfigCache = &UserConfig{Goose: GooseSettings{
		DefaultModel:    "claude-sonnet-4",
		DefaultProvider: "anthropic",
	}}

	inst := &Instance{Tool: "goose"}
	cmd := inst.buildGooseCommand("goose")
	if !strings.Contains(cmd, "GOOSE_MODEL=claude-sonnet-4 ") {
		t.Errorf("buildGooseCommand() = %q, want to contain GOOSE_MODEL", cmd)
	}
	if !strings.Contains(cmd, "GOOSE_PROVIDER=anthropic ") {
		t.Errorf("buildGooseCommand() = %q, want to contain GOOSE_PROVIDER", cmd)
	}
}

func TestBuildGooseCommand_ResumeFromOptions(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	userConfigCache = &UserConfig{}

	raw, err := MarshalToolOptions(&GooseOptions{ResumeSessionID: "20250325_200615"})
	if err != nil {
		t.Fatalf("MarshalToolOptions: %v", err)
	}
	inst := &Instance{Tool: "goose", ToolOptionsJSON: raw}
	cmd := inst.buildGooseCommand("goose")
	if !endsWith(cmd, "goose session --resume --session-id 20250325_200615") {
		t.Errorf("buildGooseCommand() = %q, want resume suffix", cmd)
	}
}

func TestBuildGooseCommand_PerSessionAutoModeOverride(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	// Config disables auto mode; per-session option enables it.
	userConfigCache = &UserConfig{Goose: GooseSettings{AutoMode: false}}

	auto := true
	raw, err := MarshalToolOptions(&GooseOptions{AutoMode: &auto})
	if err != nil {
		t.Fatalf("MarshalToolOptions: %v", err)
	}
	inst := &Instance{Tool: "goose", ToolOptionsJSON: raw}
	cmd := inst.buildGooseCommand("goose")
	if !strings.Contains(cmd, "GOOSE_MODE=auto ") {
		t.Errorf("buildGooseCommand() = %q, want per-session GOOSE_MODE=auto", cmd)
	}
}

func TestBuildGooseCommand_Passthrough(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	userConfigCache = &UserConfig{}

	inst := &Instance{Tool: "goose"}
	got := inst.buildGooseCommand("goose --some-flag")
	if !endsWith(got, "goose --some-flag") {
		t.Errorf("buildGooseCommand passthrough = %q, want suffix %q", got, "goose --some-flag")
	}
}

func TestBuildGooseCommand_WrongTool(t *testing.T) {
	inst := &Instance{Tool: "claude"}
	got := inst.buildGooseCommand("anything")
	if got != "anything" {
		t.Errorf("buildGooseCommand with wrong tool = %q, want %q", got, "anything")
	}
}

func TestGetToolEnvFile_Goose(t *testing.T) {
	oldCache := userConfigCache
	defer func() { userConfigCache = oldCache }()
	userConfigCache = &UserConfig{Goose: GooseSettings{EnvFile: "/tmp/goose.env"}}

	inst := &Instance{Tool: "goose"}
	got := inst.getToolEnvFile()
	if got != "/tmp/goose.env" {
		t.Errorf("getToolEnvFile() for goose = %q, want %q", got, "/tmp/goose.env")
	}
}
