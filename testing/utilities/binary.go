package utilities

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var (
	binaryPath string
	runnerPath string
)

type Result struct {
	Code   int
	Stdout string
	Stderr string
}

func RunSuite(m *testing.M) int {
	directory, err := os.MkdirTemp("", "beacon-e2e-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(directory)

	binaryPath = filepath.Join(directory, binaryName())
	if err := buildBinary(binaryPath, "./cmd/beacon"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	runnerPath = filepath.Join(directory, "fakerunner"+executableSuffix())
	err = buildBinary(runnerPath, "./testing/utilities/fakerunner")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return m.Run()
}

func binaryName() string {
	return "beacon" + executableSuffix()
}

func executableSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}

	return ""
}

func BinaryDirectory() string {
	return filepath.Dir(binaryPath)
}

func FakeRunner() string {
	return filepath.ToSlash(runnerPath)
}

func buildBinary(target, source string) error {
	command := exec.Command("go", "build", "-o", target, source)
	command.Dir = filepath.Join("..", "..")

	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("build beacon: %w\n%s", err, output)
	}

	return nil
}

type Options struct {
	Stdin string
	Actor string
}

func Beacon(t *testing.T, directory string, args ...string) Result {
	t.Helper()

	return BeaconWith(t, directory, Options{}, args...)
}

func BeaconWith(
	t *testing.T,
	directory string,
	options Options,
	args ...string,
) Result {
	t.Helper()

	var stdout, stderr bytes.Buffer

	command := exec.Command(binaryPath, args...)
	command.Dir = directory
	command.Env = environmentWith(options.Actor)
	command.Stdin = strings.NewReader(options.Stdin)
	command.Stdout = &stdout
	command.Stderr = &stderr

	code := 0
	if err := command.Run(); err != nil {
		var exited *exec.ExitError
		if !errors.As(err, &exited) {
			t.Fatal(err)
		}

		code = exited.ExitCode()
	}

	return Result{
		Code:   code,
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
}

func environmentWith(actor string) []string {
	var environment []string

	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "BEACON_ACTOR=") {
			environment = append(environment, entry)
		}
	}

	if actor == "" {
		return environment
	}

	return append(environment, "BEACON_ACTOR="+actor)
}
