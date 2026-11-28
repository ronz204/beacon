package integration_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

func TestCursorGetsRulesOnlyWhenItsFolderIsThere(t *testing.T) {
	plain := newBareRepository(t)
	runInstall(t, plain, "--approve")

	if present(plain, ".cursor") {
		t.Error(".cursor created without the agent")
	}

	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, ".cursor/keep", "x")
	section := "catalog:\n  paths:\n    tests: [\"tests/**\"]\n"
	utilities.WriteFile(t, root, configFile, configText(t, root)+section)

	runInstall(t, root, "--approve")

	for _, path := range []string{
		".cursor/rules/beacon-pledge.mdc",
		".cursor/rules/beacon-errors.mdc",
		".claude/skills/beacon-locate/SKILL.md",
	} {
		if !present(root, path) {
			t.Errorf("%s missing", path)
		}
	}

	pledge := utilities.ReadFile(
		t, filepath.Join(root, ".cursor/rules/beacon-pledge.mdc"),
	)
	if !strings.Contains(pledge, "globs: tests/**") ||
		!strings.Contains(pledge, "alwaysApply: false") {
		t.Errorf("pledge rule:\n%s", pledge)
	}

	errorsRule := utilities.ReadFile(
		t, filepath.Join(root, ".cursor/rules/beacon-errors.mdc"),
	)
	if !strings.Contains(errorsRule, "alwaysApply: true") {
		t.Errorf("errors rule:\n%s", errorsRule)
	}

	runInstall(t, root, "--uninstall")

	if present(root, ".cursor/rules/beacon-pledge.mdc") {
		t.Error("uninstall left a Cursor rule")
	}
}
