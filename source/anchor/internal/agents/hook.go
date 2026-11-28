package agents

type Event string

const (
	EventStart Event = "start"
	EventEdit  Event = "edit"
	EventGuard Event = "guard"
)

func Events() []Event {
	return []Event{EventStart, EventEdit, EventGuard}
}

type HookInput struct {
	Session string
	Cwd     string
	Path    string
	Command string
	Skip    bool
}

type Hooker interface {
	Name() string
	ParseHook(event Event, stdin []byte) (HookInput, error)
	RenderHook(event Event, text string) ([]byte, error)
	RenderDecision(decision, reason string) ([]byte, error)
}
