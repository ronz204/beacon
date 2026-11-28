package agents_test

import (
	"strings"
	"testing"

	"github.com/ronz204/beacon/source/anchor/internal/agents"
	"github.com/ronz204/beacon/source/anchor/internal/agents/cursor"
)

const (
	scoped = "---\npaths:\n  - \"**/*.go\"\n  - \"**/*.mod\"\n---\n\n" +
		"# Go Style\n\nBody.\n"
	always = "---\n---\n\n# Branch Names\n\nBody.\n"
	skill  = "---\ndescription: Do it.\n---\n\n# Do\n"
)

func options() agents.Options {
	return agents.Options{Pieces: []agents.Piece{
		{Pack: "core", Kind: agents.PieceRule, Name: "format", Content: scoped},
		{Pack: "git", Kind: agents.PieceRule, Name: "branch", Content: always},
		{Pack: "core", Kind: agents.PieceSkill, Name: "locate", Content: skill},
	}}
}

func filesOf(t *testing.T, agent agents.Agent) []agents.ManagedFile {
	t.Helper()

	contribution, err := agent.Contribute(options())
	if err != nil {
		t.Fatal(err)
	}

	return contribution.Files
}

func TestCursorGetsRulesAsMdcWithGlobsOrAlwaysApply(t *testing.T) {
	files := filesOf(t, cursor.Agent{})

	if len(files) != 2 {
		t.Fatalf("files = %+v", files)
	}

	format, branch := files[0], files[1]
	if format.Path != ".cursor/rules/beacon-format.mdc" ||
		branch.Path != ".cursor/rules/beacon-branch.mdc" {
		t.Errorf("paths = %q, %q", format.Path, branch.Path)
	}
	if !strings.Contains(format.Content, "globs: **/*.go,**/*.mod\n") ||
		!strings.Contains(format.Content, "alwaysApply: false\n") ||
		!strings.Contains(format.Content, "description: Go Style\n") {
		t.Errorf("format = %q", format.Content)
	}
	if !strings.Contains(branch.Content, "alwaysApply: true\n") ||
		strings.Contains(branch.Content, "globs:") {
		t.Errorf("branch = %q", branch.Content)
	}
}

func TestTwoLanguagesGetTheSuffixInTheCursorFolder(t *testing.T) {
	pieces := []agents.Piece{
		{Name: "format", Variant: "go", Kind: agents.PieceRule,
			Content: scoped},
		{Name: "format", Variant: "py", Kind: agents.PieceRule,
			Content: scoped},
	}

	contribution, err := cursor.Agent{}.Contribute(
		agents.Options{Pieces: pieces},
	)
	if err != nil {
		t.Fatal(err)
	}

	got := contribution.Files
	if len(got) != 2 || got[0].Path != ".cursor/rules/beacon-format-go.mdc" {
		t.Errorf("files = %+v", got)
	}
}

func TestCursorNeedsItsFolderToBeInstalled(t *testing.T) {
	var agent agents.Agent = cursor.Agent{}

	detectable, ok := agent.(agents.Detectable)
	if !ok || len(detectable.Markers()) == 0 {
		t.Error("cursor has no markers")
	}
}
