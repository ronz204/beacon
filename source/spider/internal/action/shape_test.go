package action_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ronz204/beacon/source/spider/internal/action"
	"github.com/ronz204/beacon/source/spider/internal/domain/thread"
)

const proposedCapability = `id: bc-aaaa
created: 2026-11-28
author: "agent:sample-agent"
name: Discounts
intent: Large baskets get a percentage off the total.
promises:
  - id: bc-bbbb
    text: A basket of 20000 cents is charged 18000 cents.
    check: {manual: Open the basket and read the total}
    status: proposed
`

func shapedRoot(t *testing.T, capability string) string {
	t.Helper()

	root := t.TempDir()
	folder := filepath.Join(root, "records", "capabilities")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(folder, "bc-aaaa-discounts.yaml")
	if err := os.WriteFile(file, []byte(capability), 0o644); err != nil {
		t.Fatal(err)
	}

	return root
}

func shapeKinds(t *testing.T, root string) []thread.SignalKind {
	t.Helper()

	result, _ := action.Brief(
		context.Background(),
		sourcesFor(root, nil),
		60,
		nil,
	)

	var kinds []thread.SignalKind
	for _, signal := range result.Signals {
		if signal.Kind == thread.SignalNoGoal ||
			signal.Kind == thread.SignalUnshaped {
			kinds = append(kinds, signal.Kind)
		}
	}

	return kinds
}

func TestBriefSignalsAProjectWithNoGoalAndOnlyProposedPromises(t *testing.T) {
	kinds := shapeKinds(t, shapedRoot(t, proposedCapability))

	want := []thread.SignalKind{thread.SignalNoGoal, thread.SignalUnshaped}
	if !slices.Equal(kinds, want) {
		t.Errorf("kinds = %v, want %v", kinds, want)
	}
}

func TestBriefSignalsNothingForAShapedProject(t *testing.T) {
	if kinds := shapeKinds(t, validRoot); len(kinds) != 0 {
		t.Errorf("kinds = %v", kinds)
	}
}
