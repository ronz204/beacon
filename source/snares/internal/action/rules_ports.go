package action

import "context"

type RuleSettings struct {
	Present   bool
	Enabled   []string
	Skip      []string
	Stacks    []string
	CommitMin int
	CommitMax int
}

type AddedLine struct {
	Path   string
	Number int
	Text   string
}

type RulePorts interface {
	Settings() RuleSettings
	Added(ctx context.Context) ([]AddedLine, error)
	Branch(ctx context.Context) string
}
