package claude

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/ronz204/beacon/source/anchor/internal/agents"
)

const (
	name         = "claude-code"
	startEvent   = "SessionStart"
	editEvent    = "PreToolUse"
	toolEdit     = "Edit"
	toolWrite    = "Write"
	sessionBlank = "the hook input has no session id"
)

var editTools = []string{toolEdit, toolWrite}

type Agent struct{}

type hookPayload struct {
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath string `json:"file_path"`
		Command  string `json:"command"`
	} `json:"tool_input"`
}

type hookOutput struct {
	Specific hookSpecific `json:"hookSpecificOutput"`
}

type hookSpecific struct {
	EventName string `json:"hookEventName"`
	Context   string `json:"additionalContext,omitempty"`
	Decision  string `json:"permissionDecision,omitempty"`
	Reason    string `json:"permissionDecisionReason,omitempty"`
}

func (Agent) Name() string {
	return name
}

func (Agent) ParseHook(
	event agents.Event,
	stdin []byte,
) (agents.HookInput, error) {
	var payload hookPayload
	if err := json.Unmarshal(stdin, &payload); err != nil {
		return agents.HookInput{}, err
	}
	if payload.SessionID == "" {
		return agents.HookInput{}, errBlankSession
	}

	input := agents.HookInput{
		Session: payload.SessionID,
		Cwd:     payload.Cwd,
		Path:    payload.ToolInput.FilePath,
	}
	switch event {
	case agents.EventEdit:
		input.Skip = !isEdit(payload)
	case agents.EventGuard:
		input.Command = payload.ToolInput.Command
		input.Skip = !isShell(payload) && !isEdit(payload)
	}

	return input, nil
}

func isEdit(payload hookPayload) bool {
	if payload.ToolInput.FilePath == "" {
		return false
	}

	return slices.Contains(editTools, payload.ToolName)
}

func isShell(payload hookPayload) bool {
	if payload.ToolInput.Command == "" {
		return false
	}

	return slices.Contains(shellTools, payload.ToolName)
}

func (Agent) RenderHook(event agents.Event, text string) ([]byte, error) {
	if text == "" {
		return nil, nil
	}

	return encode(hookSpecific{EventName: eventName(event), Context: text})
}

func (Agent) RenderDecision(decision, reason string) ([]byte, error) {
	if decision == "" {
		return nil, nil
	}

	return encode(hookSpecific{
		EventName: editEvent,
		Decision:  decision,
		Reason:    "Beacon: " + reason,
	})
}

func encode(specific hookSpecific) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(hookOutput{Specific: specific})

	return buffer.Bytes(), err
}

func eventName(event agents.Event) string {
	if event == agents.EventEdit || event == agents.EventGuard {
		return editEvent
	}

	return startEvent
}
