package files_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ronz204/beacon/source/anchor/internal/action"
	"github.com/ronz204/beacon/source/anchor/internal/driver/files"
	"github.com/ronz204/beacon/source/system"
)

func newRepo(t *testing.T) (files.Repo, string) {
	t.Helper()

	directory := t.TempDir()
	_, err := system.Git(context.Background(), directory, "init", "-q")
	if err != nil {
		t.Skipf("git is not available: %v", err)
	}

	repo, err := files.Open(context.Background(), directory)
	if err != nil {
		t.Fatal(err)
	}

	return repo, directory
}

func TestWriteThenReadRoundTrips(t *testing.T) {
	ctx := context.Background()
	repo, _ := newRepo(t)

	if err := repo.Write(ctx, ".claude/settings.json", "{}\r\n"); err != nil {
		t.Fatal(err)
	}

	text, exists, err := repo.Read(ctx, ".claude/settings.json")
	if err != nil || !exists || text != "{}\r\n" {
		t.Errorf("text %q, exists %v, err %v", text, exists, err)
	}
}

func TestReadOfAMissingFileIsNotAnError(t *testing.T) {
	repo, _ := newRepo(t)

	text, exists, err := repo.Read(context.Background(), "AGENTS.md")
	if err != nil || exists || text != "" {
		t.Errorf("text %q, exists %v, err %v", text, exists, err)
	}
}

func TestBackupLandsUnderTheGitFolder(t *testing.T) {
	ctx := context.Background()
	repo, directory := newRepo(t)

	if err := repo.Backup(ctx, "stamp", "CLAUDE.md", "old"); err != nil {
		t.Fatal(err)
	}

	saved := filepath.Join(
		directory, ".git", "beacon", "backups", "stamp", "CLAUDE.md",
	)
	data, err := os.ReadFile(saved)
	if err != nil || string(data) != "old" {
		t.Errorf("backup %q, err %v", data, err)
	}
}

func TestPathsOutsideTheRepoAreRejected(t *testing.T) {
	ctx := context.Background()
	repo, _ := newRepo(t)

	for _, path := range []string{"../escape.md", "/abs.md", ".."} {
		err := repo.Write(ctx, path, "x")

		var failure action.InstallError
		if !errors.As(err, &failure) || failure.Code != action.FilePathInvalid {
			t.Errorf("path %q: err = %v", path, err)
		}
	}
}

func TestBackupsOlderThanThirtyDaysArePruned(t *testing.T) {
	ctx := context.Background()
	repo, directory := newRepo(t)
	backups := filepath.Join(directory, ".git", "beacon", "backups")

	for _, name := range []string{"20200101T000000", "notes"} {
		folder := filepath.Join(backups, name)
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	fresh := time.Now().Format(files.StampLayout)
	if err := repo.Backup(ctx, fresh, "CLAUDE.md", "old"); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(backups)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	if len(names) != 2 || names[0] != fresh || names[1] != "notes" {
		t.Errorf("backups = %v", names)
	}
}

func TestRemovingASkillFileDropsItsEmptyFolder(t *testing.T) {
	ctx := context.Background()
	repo, root := newRepo(t)
	file := ".claude/skills/beacon-sample/SKILL.md"

	if err := repo.Write(ctx, file, "x"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remove(ctx, file); err != nil {
		t.Fatal(err)
	}

	folder := filepath.Join(root, ".claude/skills/beacon-sample")
	if _, err := os.Stat(folder); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the folder is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude/skills")); err != nil {
		t.Errorf("the skills folder must stay: %v", err)
	}
}

func TestRemovingARuleFileKeepsItsFolder(t *testing.T) {
	ctx := context.Background()
	repo, root := newRepo(t)

	if err := repo.Write(ctx, ".claude/rules/beacon-a.md", "x"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remove(ctx, ".claude/rules/beacon-a.md"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, ".claude/rules")); err != nil {
		t.Errorf("the rules folder must stay: %v", err)
	}
}

func TestASiblingHookIsWrittenAsAHookAndBackedUpByItsOwnName(t *testing.T) {
	ctx := context.Background()
	repo, directory := newRepo(t)

	sibling := repo.SiblingHook("commit-msg")
	if sibling != ".git/hooks/commit-msg" {
		t.Fatalf("sibling = %q", sibling)
	}

	if err := repo.Write(ctx, sibling, "#!/bin/sh\n"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Backup(ctx, "stamp", sibling, "old"); err != nil {
		t.Fatal(err)
	}

	written := filepath.Join(directory, ".git", "hooks", "commit-msg")
	info, err := os.Stat(written)
	if err != nil || info.Mode()&0o100 == 0 && !isWindows() {
		t.Errorf("hook mode = %v, err %v", info, err)
	}
}

func isWindows() bool {
	return runtime.GOOS == "windows"
}
