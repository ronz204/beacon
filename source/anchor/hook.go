package anchor

import (
	"github.com/ronz204/beacon/source/anchor/internal/action"
	"github.com/ronz204/beacon/source/anchor/internal/agents"
	"github.com/ronz204/beacon/source/anchor/internal/agents/claude"
)

func hooks() action.Hooks {
	return action.Hooks{Agents: []agents.Hooker{claude.Agent{}}}
}

type Verdict struct {
	Decision string
	Reason   string
}

func Guard(input HookInput) Verdict {
	verdict := action.GuardCommand(input.Command)
	if verdict.Decision == action.Allow && input.Path != "" {
		verdict = action.GuardPath(input.Path)
	}

	return Verdict(verdict)
}

func RenderDecision(agent string, verdict Verdict) ([]byte, error) {
	return hooks().RenderDecision(agent, verdict.Decision, verdict.Reason)
}

func ParseHook(agent, event string, stdin []byte) (HookInput, error) {
	input, err := hooks().Parse(agent, event, stdin)
	if err != nil {
		return HookInput{}, err
	}

	return HookInput(input), nil
}

func RenderHook(agent, event, text string) ([]byte, error) {
	return hooks().Render(agent, event, text)
}
