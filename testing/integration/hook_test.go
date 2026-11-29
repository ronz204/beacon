package integration_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

type hookReply struct {
	Specific struct {
		EventName string `json:"hookEventName"`
		Context   string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

func hookPayload(t *testing.T, fields map[string]any) string {
	t.Helper()

	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func editPayload(t *testing.T, root, tool, file string) string {
	t.Helper()

	return hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        root,
		"tool_name":  tool,
		"tool_input": map[string]any{"file_path": file},
	})
}

func runHook(t *testing.T, root, event, stdin string) utilities.Result {
	t.Helper()

	return utilities.BeaconWith(
		t,
		root,
		utilities.Options{Stdin: stdin},
		"hook", event, "--agent", "claude-code",
	)
}

func TestHookStartInjectsTheBrief(t *testing.T) {
	root := utilities.NewRepository(t)
	stdin := hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        root,
		"source":     "compact",
	})

	result := runHook(t, root, "start", stdin)

	var reply hookReply
	if err := json.Unmarshal([]byte(result.Stdout), &reply); err != nil {
		t.Fatalf("stdout %q: %v", result.Stdout, err)
	}

	if result.Code != 0 || reply.Specific.EventName != "SessionStart" {
		t.Errorf("code %d, reply %+v", result.Code, reply)
	}
	if strings.TrimSpace(reply.Specific.Context) == "" {
		t.Error("the brief was empty")
	}
}

func TestHookEditInjectsOnlyTheFirstTimePerFile(t *testing.T) {
	root := utilities.NewRepository(t)
	file := filepath.Join(root, "src", "auth", "login.go")
	stdin := editPayload(t, root, "Edit", file)

	first := runHook(t, root, "edit", stdin)
	second := runHook(t, root, "edit", stdin)

	var reply hookReply
	if err := json.Unmarshal([]byte(first.Stdout), &reply); err != nil {
		t.Fatalf("stdout %q: %v", first.Stdout, err)
	}

	if first.Code != 0 || reply.Specific.EventName != "PreToolUse" {
		t.Errorf("first: code %d, reply %+v", first.Code, reply)
	}
	if strings.Contains(first.Stdout, "permissionDecision") {
		t.Errorf("the hook decided permissions: %s", first.Stdout)
	}
	if second.Code != 0 || strings.TrimSpace(second.Stdout) != "" {
		t.Errorf("second: %+v", second)
	}
}

func TestHookEditIgnoresWhatIsNotAnEditInsideTheRepository(t *testing.T) {
	root := utilities.NewRepository(t)
	outside := filepath.Join(t.TempDir(), "other.go")
	inside := filepath.Join(root, "src", "auth", "login.go")

	cases := []string{
		editPayload(t, root, "Read", inside),
		editPayload(t, root, "Edit", outside),
		editPayload(t, root, "Edit", ""),
	}

	for _, stdin := range cases {
		result := runHook(t, root, "edit", stdin)

		if result.Code != 0 || strings.TrimSpace(result.Stdout) != "" {
			t.Errorf("stdin %s: %+v", stdin, result)
		}
	}
}

func TestHookStaysSilentOutsideABeaconProject(t *testing.T) {
	root := newBareRepository(t)
	stdin := hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        root,
	})

	result := runHook(t, root, "start", stdin)

	if result.Code != 0 || result.Stdout != "" || result.Stderr != "" {
		t.Errorf("result = %+v", result)
	}
}

func TestHookNeverFailsTheSession(t *testing.T) {
	root := utilities.NewRepository(t)
	good := hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        root,
	})

	broken := utilities.NewRepository(t)
	utilities.WriteFile(t, broken, ".beacon/config.yaml", "schema: [")
	brokenState := hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        broken,
	})

	cases := map[string]utilities.Result{
		"invalid json":  runHook(t, root, "start", "nope"),
		"no session":    runHook(t, root, "start", `{"cwd":"x"}`),
		"bad event":     runHook(t, root, "stop", good),
		"invalid state": runHook(t, broken, "start", brokenState),
		"unknown agent": utilities.BeaconWith(
			t, root, utilities.Options{Stdin: good}, "hook", "start",
			"--agent", "sample-agent",
		),
	}

	for name, result := range cases {
		if result.Code != 0 || result.Stdout != "" {
			t.Errorf("%s: code %d, stdout %q", name, result.Code, result.Stdout)
		}
		if !strings.Contains(result.Stderr, "beacon hook:") {
			t.Errorf("%s: stderr %q", name, result.Stderr)
		}
	}
}

func TestHookCountsWhatItInjects(t *testing.T) {
	root := utilities.NewRepository(t)
	file := filepath.Join(root, "src", "auth", "login.go")
	stdin := editPayload(t, root, "Edit", file)

	runHook(t, root, "edit", stdin)
	runHook(t, root, "edit", stdin)

	data := utilities.ReadFile(
		t, filepath.Join(root, ".git", "beacon", "metrics.json"),
	)

	var metrics struct {
		Sessions map[string]struct {
			Events map[string]struct {
				Calls    int `json:"calls"`
				Injected int `json:"injected"`
			} `json:"events"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(data), &metrics); err != nil {
		t.Fatal(err)
	}

	edit := metrics.Sessions["sample-session"].Events["edit"]
	if edit.Calls != 2 || edit.Injected != 1 {
		t.Errorf("edit = %+v", edit)
	}
}

func TestAnApprovalCarriesTheAgentThatHookedTheSession(t *testing.T) {
	root := utilities.NewRepository(t)
	start := hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        root,
	})
	runHook(t, root, "start", start)

	payload := weakenedLockout(t, root)
	result := record(t, root, "", payload, "--approve")

	text := utilities.ReadFile(t, filepath.Join(root, capabilityPath))
	if result.Code != 0 || !strings.Contains(text, `via: "agent:claude-code"`) {
		t.Fatalf("code %d, text:\n%s", result.Code, text)
	}
}

func TestAnApprovalWithoutAHookedSessionIsFromAnUnknownAgent(t *testing.T) {
	root := utilities.NewRepository(t)

	payload := weakenedLockout(t, root)
	result := record(t, root, "", payload, "--approve")

	text := utilities.ReadFile(t, filepath.Join(root, capabilityPath))
	if result.Code != 0 || !strings.Contains(text, `via: "agent:unknown"`) {
		t.Fatalf("code %d, text:\n%s", result.Code, text)
	}
}

func TestHookFindsTheProjectFromASubdirectory(t *testing.T) {
	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "src/auth/login.go", "package auth")
	nested := filepath.Join(root, "src", "auth")
	stdin := hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        nested,
		"source":     "resume",
	})

	result := runHook(t, nested, "start", stdin)

	if result.Code != 0 || !strings.Contains(result.Stdout, "SessionStart") {
		t.Errorf("code %d, stdout %q", result.Code, result.Stdout)
	}
}

type guardReply struct {
	Specific struct {
		EventName string `json:"hookEventName"`
		Decision  string `json:"permissionDecision"`
		Reason    string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

func guardPayload(t *testing.T, root, tool, command string) string {
	t.Helper()

	return hookPayload(t, map[string]any{
		"session_id": "sample-session",
		"cwd":        root,
		"tool_name":  tool,
		"tool_input": map[string]any{"command": command},
	})
}

func TestTheGuardDeniesACommitThatSkipsTheHook(t *testing.T) {
	root := newBareRepository(t)

	for _, tool := range []string{"Bash", "PowerShell"} {
		stdin := guardPayload(t, root, tool, `git commit --no-verify -m "x"`)
		result := runHook(t, root, "guard", stdin)

		var reply guardReply
		if err := json.Unmarshal([]byte(result.Stdout), &reply); err != nil {
			t.Fatalf("%s: %v\n%s", tool, err, result.Stdout)
		}

		if result.Code != 0 || reply.Specific.Decision != "deny" ||
			reply.Specific.EventName != "PreToolUse" ||
			!strings.Contains(reply.Specific.Reason, "pre-commit") {
			t.Errorf("%s: code %d, reply %+v", tool, result.Code, reply)
		}
	}
}

func TestTheGuardStaysSilentForOrdinaryCommandsAndOtherTools(t *testing.T) {
	root := newBareRepository(t)

	cases := []string{
		guardPayload(t, root, "Bash", `git commit -m "feat(anchor): add it"`),
		guardPayload(t, root, "Bash", `go test ./...`),
		guardPayload(t, root, "Read", `git commit --no-verify`),
		`not json`,
	}

	for _, stdin := range cases {
		result := runHook(t, root, "guard", stdin)

		if result.Code != 0 || strings.TrimSpace(result.Stdout) != "" {
			t.Errorf("stdin %s: code %d, stdout %q", stdin, result.Code,
				result.Stdout)
		}
	}
}

func TestTheGuardDeniesOrAsksBeforeTheHooksAreTouched(t *testing.T) {
	root := newBareRepository(t)

	cases := []struct {
		tool, file, decision string
	}{
		{"Edit", filepath.Join(root, ".git", "hooks", "pre-commit"), "deny"},
		{"Write", filepath.Join(root, ".claude", "settings.json"), "ask"},
	}

	for _, c := range cases {
		stdin := editPayload(t, root, c.tool, c.file)
		result := runHook(t, root, "guard", stdin)

		var reply guardReply
		if err := json.Unmarshal([]byte(result.Stdout), &reply); err != nil {
			t.Fatalf("%s: %v\n%s", c.file, err, result.Stdout)
		}

		if result.Code != 0 || reply.Specific.Decision != c.decision {
			t.Errorf("%s: code %d, reply %+v", c.file, result.Code, reply)
		}
	}
}

func TestTheGuardSeesThroughAShellWrapper(t *testing.T) {
	root := newBareRepository(t)
	command := `bash -c "git commit --no-verify -m 'x'"`

	result := runHook(t, root, "guard", guardPayload(t, root, "Bash", command))

	var reply guardReply
	if err := json.Unmarshal([]byte(result.Stdout), &reply); err != nil {
		t.Fatalf("%v\n%s", err, result.Stdout)
	}
	if reply.Specific.Decision != "deny" {
		t.Errorf("reply = %+v", reply)
	}
}
