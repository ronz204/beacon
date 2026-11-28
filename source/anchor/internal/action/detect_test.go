package action_test

import (
	"context"
	"testing"

	"github.com/ronz204/beacon/source/anchor/internal/action"
	"github.com/ronz204/beacon/source/anchor/internal/agents"
	"github.com/ronz204/beacon/source/anchor/internal/driver/double"
)

type markedAgent struct{}

func (markedAgent) Name() string { return "marked" }

func (markedAgent) Moments() []agents.Moment { return nil }

func (markedAgent) Markers() []string { return []string{".marked"} }

func (markedAgent) Contribute(agents.Options) (agents.Contribution, error) {
	return agents.Contribution{Files: []agents.ManagedFile{{
		Path:    ".marked/rules/one.md",
		Part:    agents.PartRule,
		Content: "---\nbeacon: 0123456789abcdef\n---\n",
	}}}, nil
}

func agentNames(plan action.Plan) []string {
	var names []string

	for _, agent := range plan.Agents {
		names = append(names, agent.Name)
	}

	return names
}

func TestAnAgentWithMarkersIsInstalledOnlyWhenItsFolderExists(t *testing.T) {
	ctx := context.Background()

	absent := double.NewFiles(map[string]string{})
	plan, err := newPlanner(t, absent, markedAgent{}).Plan(
		ctx, agents.Options{},
	)
	if err != nil || len(agentNames(plan)) != 0 {
		t.Fatalf("absent: agents = %v, err %v", agentNames(plan), err)
	}

	present := double.NewFiles(map[string]string{".marked/notes.md": "x"})
	plan, err = newPlanner(t, present, markedAgent{}).Plan(
		ctx, agents.Options{},
	)
	if err != nil || len(agentNames(plan)) != 1 {
		t.Fatalf("present: agents = %v, err %v", agentNames(plan), err)
	}
}

func TestUninstallReachesAnAgentWhoseFolderIsGone(t *testing.T) {
	files := double.NewFiles(map[string]string{
		".marked/rules/one.md": "---\nbeacon: 0123456789abcdef\n---\n",
	})

	plan, err := newPlanner(t, files, markedAgent{}).Withdraw(
		context.Background(), agents.Options{},
	)

	if err != nil || len(agentNames(plan)) != 1 {
		t.Fatalf("agents = %v, err %v", agentNames(plan), err)
	}
}
