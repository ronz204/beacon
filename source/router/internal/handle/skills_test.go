package handle

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ronz204/beacon/source/spider"
)

func installSkills(t *testing.T, names ...string) string {
	t.Helper()

	root := t.TempDir()
	for _, name := range names {
		folder := filepath.Join(root, ".claude", "skills", "beacon-"+name)
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}

		file := filepath.Join(folder, "SKILL.md")
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func TestEachSignalPointsToItsSkill(t *testing.T) {
	root := installSkills(t, "sphinx", "hecate", "medusa")
	signals := []spider.Signal{
		{Kind: "blocked", Record: "bc-0001"},
		{Kind: "red", Record: "bc-0002"},
		{Kind: "red", Record: "bc-0003"},
		{Kind: "stale", Record: "bc-0004"},
		{Kind: "drift", Record: "bc-0005"},
	}

	got := skillPointers(root, signals)

	want := []string{
		"beacon-sphinx covers an open question that blocks work",
		"beacon-hecate covers a red promise",
		"the person can run /beacon-medusa for a stale decision",
	}
	if !slices.Equal(got, want) {
		t.Errorf("pointers = %q", got)
	}
}

func TestASkillThatIsNotInstalledIsNeverNamed(t *testing.T) {
	root := installSkills(t, "hecate")
	signals := []spider.Signal{
		{Kind: "blocked", Record: "bc-0001"},
		{Kind: "stale", Record: "bc-0002"},
	}

	if got := skillPointers(root, signals); len(got) != 0 {
		t.Errorf("pointers = %q", got)
	}
}

func TestTheShapeSignalsShareOneLine(t *testing.T) {
	root := installSkills(t, "sphinx")
	signals := []spider.Signal{
		{Kind: "no_goal"},
		{Kind: "unshaped", Record: "bc-0006"},
	}

	got := skillPointers(root, signals)

	want := []string{"beacon-sphinx covers a product that is not shaped yet"}
	if !slices.Equal(got, want) {
		t.Errorf("pointers = %q", got)
	}
}
