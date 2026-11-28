package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

const (
	commitHookFile = ".git/hooks/commit-msg"
	goodSubject    = "docs(sample): add a short note on the tiers"
)

func gitRepository(t *testing.T) string {
	t.Helper()

	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")
	runInstall(
		t, root, "--approve", "--pack", "core", "--pack", "git",
		"--pack", "arch",
	)
	utilities.Git(t, root, "add", ".")
	_, err := utilities.GitWithBeacon(
		t, root, "commit", "-q", "--no-verify", "-m", "x",
	)
	if err != nil {
		t.Fatal(err)
	}

	return root
}

func commitFile(
	t *testing.T,
	root, name, text, message string,
) (string, error) {
	t.Helper()

	utilities.WriteFile(t, root, name, text)
	utilities.Git(t, root, "add", name)

	return utilities.GitWithBeacon(t, root, "commit", "-q", "-m", message)
}

func TestTheGitPackBlocksABadCommitMessageAndLetsAGoodOneThrough(t *testing.T) {
	root := gitRepository(t)

	blocked, err := commitFile(t, root, "a.md", "a\n", "wip stuff")
	if err == nil || !strings.Contains(blocked, "commit rule") {
		t.Fatalf("the message was not blocked: %v\n%s", err, blocked)
	}

	passed, err := utilities.GitWithBeacon(
		t, root, "commit", "-q", "-m", goodSubject,
	)
	if err != nil {
		t.Fatalf("a good message was blocked: %v\n%s", err, passed)
	}
}

func TestTheGitPackBlocksABadBranchName(t *testing.T) {
	root := gitRepository(t)
	utilities.Git(t, root, "checkout", "-q", "-b", "Fix_Stuff")

	blocked, err := commitFile(t, root, "a.md", "a\n", goodSubject)
	if err == nil || !strings.Contains(blocked, "branch rule") {
		t.Fatalf("the branch was not blocked: %v\n%s", err, blocked)
	}

	utilities.Git(t, root, "branch", "-q", "-m", "feat/add-tier-note")

	passed, err := utilities.GitWithBeacon(
		t, root, "commit", "-q", "-m", goodSubject,
	)
	if err != nil {
		t.Fatalf("a good branch was blocked: %v\n%s", err, passed)
	}
}

func TestACommitWithALongGoLineIsBlockedOnlyForTheAddedLine(t *testing.T) {
	root := gitRepository(t)
	long := "package sample\n\nvar Long = \"" + strings.Repeat("x", 80) + "\"\n"

	blocked, err := commitFile(t, root, "long.go", long, goodSubject)
	if err == nil || !strings.Contains(blocked, "format rule") {
		t.Fatalf("the long line was not blocked: %v\n%s", err, blocked)
	}
	if !strings.Contains(blocked, "long.go:3") {
		t.Errorf("the line is not named:\n%s", blocked)
	}
}

func TestADomainFileThatImportsTheOperatingSystemIsBlocked(t *testing.T) {
	root := gitRepository(t)
	domain := "package order\n\nimport \"os\"\n\nvar _ = os.Args\n"

	blocked, err := commitFile(
		t, root, "internal/domain/order/order_entity.go", domain, goodSubject,
	)
	if err == nil || !strings.Contains(blocked, "domain rule") {
		t.Fatalf("the import was not blocked: %v\n%s", err, blocked)
	}
}

func TestOnlyTheGitPackInstallsTheCommitMessageHookAndUninstallRemovesIt(
	t *testing.T,
) {
	plain := newBareRepository(t)
	runInstall(t, plain)

	path := filepath.Join(plain, filepath.FromSlash(commitHookFile))
	if _, err := os.Stat(path); err == nil {
		t.Error("core alone installed the commit-msg hook")
	}

	root := gitRepository(t)
	path = filepath.Join(root, filepath.FromSlash(commitHookFile))
	if !strings.Contains(utilities.ReadFile(t, path), "snares commit-msg") {
		t.Error("the git pack did not install the commit-msg hook")
	}

	runInstall(t, root, "--uninstall")

	if _, err := os.Stat(path); err == nil {
		t.Error("uninstall left the commit-msg hook")
	}
}

func TestOtherAgentsGetPiecesOnlyWhenTheirFolderIsThere(t *testing.T) {
	plain := newBareRepository(t)
	runInstall(t, plain, "--approve")

	for _, path := range []string{
		".cursor", ".github/instructions", ".agents",
	} {
		if present(plain, path) {
			t.Errorf("%s created without the agent", path)
		}
	}

	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")
	for _, marker := range []string{
		".cursor/keep", ".github/copilot-instructions.md", ".codex/keep",
	} {
		utilities.WriteFile(t, root, marker, "x\n")
	}

	runInstall(t, root, "--approve", "--pack", "core", "--pack", "git")

	want := []string{
		".cursor/rules/beacon-format.mdc",
		".github/instructions/beacon-format.instructions.md",
		".agents/skills/beacon-locate/SKILL.md",
		".claude/skills/beacon-locate/SKILL.md",
	}
	for _, path := range want {
		if !present(root, path) {
			t.Errorf("%s missing", path)
		}
	}

	cursorRule := utilities.ReadFile(
		t, filepath.Join(root, ".cursor/rules/beacon-format.mdc"),
	)
	if !strings.Contains(cursorRule, "globs: **/*.go") {
		t.Errorf("cursor rule:\n%s", cursorRule)
	}

	runInstall(t, root, "--uninstall")

	for _, path := range want {
		if present(root, path) {
			t.Errorf("uninstall left %s", path)
		}
	}
}
