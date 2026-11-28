package claude_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ronz204/beacon/source/anchor/internal/agents/claude"
)

func writeSkill(t *testing.T, root, folder string) {
	t.Helper()

	target := filepath.Join(root, ".claude", "skills", folder)
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(target, "SKILL.md")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInstalledSkillsListsOnlyBeaconOnesWithTheirFile(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "beacon-hecate")
	writeSkill(t, root, "mine")
	empty := filepath.Join(root, ".claude", "skills", "beacon-ghost")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}

	got := claude.InstalledSkills(root)

	if !slices.Equal(got, []string{"hecate"}) {
		t.Errorf("skills = %v", got)
	}
}

func TestInstalledSkillsOfAProjectWithoutThemIsEmpty(t *testing.T) {
	if got := claude.InstalledSkills(t.TempDir()); len(got) != 0 {
		t.Errorf("skills = %v", got)
	}
}
