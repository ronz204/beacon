package benchmark

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Agent interface {
	Run(ctx context.Context, directory string, task Task) (io.ReadCloser, error)
}

type Replay struct {
	Transcript string
}

func (r Replay) Run(
	_ context.Context,
	_ string,
	_ Task,
) (io.ReadCloser, error) {
	return os.Open(r.Transcript)
}

type ClaudeCode struct {
	Model     string
	Path      string
	Timeout   time.Duration
	Allowed   []string
	extraPath string
}

func NewClaudeCode(model, binaries string) ClaudeCode {
	return ClaudeCode{
		Model:     model,
		Path:      "claude",
		Timeout:   10 * time.Minute,
		Allowed:   claudeAllowed,
		extraPath: binaries,
	}
}

var claudeAllowed = []string{
	"Read", "Edit", "Write", "Glob", "Grep",
	"Bash(go *)", "PowerShell(go *)",
	"Bash(gofmt *)", "PowerShell(gofmt *)",
	"Bash(git status*)", "Bash(git diff*)",
	"PowerShell(git status*)", "PowerShell(git diff*)",
}

func (c ClaudeCode) Run(
	ctx context.Context,
	directory string,
	task Task,
) (io.ReadCloser, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	args := []string{
		"-p", task.Request,
		"--output-format", "stream-json",
		"--verbose",
		"--include-hook-events",
		"--model", c.Model,
		"--allowedTools", strings.Join(c.Allowed, ","),
	}

	settings := filepath.Join(directory, ".claude", "settings.json")
	if _, err := os.Stat(settings); err == nil {
		args = append(args, "--settings", settings)
	}

	var stdout bytes.Buffer

	command := exec.CommandContext(ctx, c.Path, args...)
	command.Dir = directory
	command.Stdout = &stdout
	command.Env = append(
		os.Environ(),
		"PATH="+c.extraPath+string(os.PathListSeparator)+os.Getenv("PATH"),
	)

	err := command.Run()
	empty := err != nil && stdout.Len() == 0
	if ctx.Err() != nil || empty {
		return nil, fmt.Errorf("claude: %w", errors.Join(err, ctx.Err()))
	}

	return io.NopCloser(&stdout), nil
}
