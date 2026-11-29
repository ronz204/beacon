package output_test

import (
	"slices"
	"testing"

	"github.com/ronz204/beacon/source/router/internal/output"
	"github.com/ronz204/beacon/source/spider"
)

func TestASignalLineHasNoTrailingSpaceWithoutASubject(t *testing.T) {
	got := output.SignalLines([]spider.Signal{
		{Kind: "no_goal"},
		{Kind: "red", Record: "bc-0002"},
		{Kind: "tension", Record: "bc-1", Relation: "serves", Related: "bc-2"},
	})

	want := []string{
		"signal: no_goal",
		"signal: red bc-0002",
		"signal: tension bc-1 serves bc-2",
	}
	if !slices.Equal(got, want) {
		t.Errorf("lines = %q, want %q", got, want)
	}
}
