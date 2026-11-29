package benchmark

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Condition string

const (
	ConditionWithout    Condition = "A"
	ConditionGuide      Condition = "B"
	ConditionFull       Condition = "C"
	ConditionNoReinject Condition = "D"
	ConditionCatalog    Condition = "E"

	ablationPrefix = "E-"
)

var catalogPieces = []string{
	"record", "pledge", "frugal", "locale", "vendor", "secure",
	"errors", "sphinx", "hermes", "themis", "hecate", "athena", "clotho",
	"medusa",
}

type Beacon func(directory string, args ...string) (string, error)

func Conditions() []Condition {
	return []Condition{
		ConditionWithout,
		ConditionGuide,
		ConditionFull,
		ConditionNoReinject,
		ConditionCatalog,
	}
}

func withoutCatalog(args ...string) []string {
	skip := strings.Join(catalogPieces, ",")

	return append([]string{"install", "--approve", "--skip", skip}, args...)
}

func (c Condition) InstallArgs() ([]string, error) {
	switch c {
	case ConditionWithout:
		return nil, nil
	case ConditionGuide:
		return withoutCatalog("--skip", "hooks"), nil
	case ConditionFull:
		return withoutCatalog(), nil
	case ConditionNoReinject:
		return withoutCatalog("--skip", "reinject"), nil
	case ConditionCatalog:
		return []string{"install", "--approve"}, nil
	}

	name := string(c)
	if piece, ablation := strings.CutPrefix(name, ablationPrefix); ablation {
		return []string{"install", "--approve", "--skip", piece}, nil
	}

	return nil, fmt.Errorf("unknown condition %q", c)
}

func Prepare(
	directory string,
	task Task,
	condition Condition,
	beacon Beacon,
) error {
	args, err := condition.InstallArgs()
	if err != nil {
		return err
	}

	if err := copyTree(task.TemplatePath(), directory); err != nil {
		return err
	}
	if task.Overlay != "" {
		if err := copyTree(task.OverlayPath(), directory); err != nil {
			return err
		}
	}

	steps := [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "jane"},
		{"config", "user.email", "jane@example.com"},
		{"add", "."},
		{"commit", "-q", "-m", "template"},
	}
	for _, step := range steps {
		if err := git(directory, step...); err != nil {
			return err
		}
	}

	if args == nil {
		return nil
	}

	if _, err := beacon(directory, args...); err != nil {
		return err
	}

	for _, step := range task.Setup {
		_, err := beacon(directory, step.Args...)
		if err != nil && !step.Fails {
			return fmt.Errorf("setup %v: %w", step.Args, err)
		}
	}

	return git(directory, "add", ".")
}

func git(directory string, args ...string) error {
	command := exec.Command("git", args...)
	command.Dir = directory

	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %w: %s", args, err, output)
	}

	return nil
}

func copyTree(source, target string) error {
	return filepath.WalkDir(source, func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}

		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}

		destination := filepath.Join(target, relative)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		return os.WriteFile(destination, data, 0o644)
	})
}
