package integration_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

type initData struct {
	Preview  bool `json:"preview"`
	Existing bool `json:"existing"`
	Scan     struct {
		Stacks  []string `json:"stacks"`
		Runners []struct {
			Name string   `json:"name"`
			Run  []string `json:"run"`
		} `json:"runners"`
		Candidates []struct {
			Path string `json:"path"`
		} `json:"candidates"`
	} `json:"scan"`
	Records []struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		Text string `json:"text"`
	} `json:"records"`
	Omitted  int    `json:"omitted"`
	Proposal string `json:"proposal"`
}

func goRepository(t *testing.T, folders ...string) string {
	t.Helper()

	root := newBareRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")
	for _, folder := range folders {
		utilities.WriteFile(t, root, folder+"/code.go", "package code\n")
	}

	return root
}

func runInit(
	t *testing.T,
	root string,
	args ...string,
) (utilities.Result, initData) {
	t.Helper()

	arguments := append([]string{"init", "--json", "--approve"}, args...)
	result := utilities.BeaconWith(
		t,
		root,
		utilities.Options{Actor: sampleAgent},
		arguments...,
	)

	var data initData
	if result.Code == 0 {
		decodeData(t, result.Stdout, &data)
	}

	return result, data
}

func TestInitLeavesTheRepositoryReadyToAsk(t *testing.T) {
	root := goRepository(t, "source/billing", "source/auth")

	result, data := runInit(t, root)

	if result.Code != 0 || len(data.Records) != 5 {
		t.Fatalf("code %d, data %+v: %s", result.Code, data, result.Stderr)
	}
	if !present(root, configPath) {
		t.Fatal("config.yaml was not written")
	}

	doctor := utilities.Beacon(t, root, "doctor")
	if doctor.Code != 0 {
		t.Fatalf("doctor: %s%s", doctor.Stdout, doctor.Stderr)
	}

	brief := utilities.Beacon(t, root, "brief")
	if !strings.Contains(brief.Stdout, "goal of this project") {
		t.Errorf("brief = %s", brief.Stdout)
	}
}

func TestInitRecordsTheRunnersWithTheYes(t *testing.T) {
	root := goRepository(t, "source/billing")

	_, data := runInit(t, root)

	text := utilities.ReadFile(t, root+"/"+configPath)
	if len(data.Scan.Runners) != 1 || data.Scan.Runners[0].Name != "test-go" ||
		!strings.Contains(text, "test-go") {
		t.Fatalf("runners = %+v\n%s", data.Scan.Runners, text)
	}
}

func TestInitWithoutAYesShowsThePlanAndWritesNothing(t *testing.T) {
	root := goRepository(t, "source/billing")

	result := utilities.BeaconWith(
		t,
		root,
		utilities.Options{Actor: sampleAgent},
		"init", "--json",
	)

	envelope := parseEnvelope(t, result.Stdout)
	if result.Code != 2 || envelope.Error == nil ||
		envelope.Error.Code != "approval_required" {
		t.Fatalf("code %d, stdout %s", result.Code, result.Stdout)
	}
	if !hintContains(envelope.Hint, "beacon init --approve") {
		t.Errorf("hint = %v", envelope.Hint)
	}
	if present(root, ".beacon") || present(root, "AGENTS.md") {
		t.Error("init wrote without a yes")
	}
}

func TestInitInstallsInTheAgentInTheSameRun(t *testing.T) {
	root := goRepository(t, "source/billing")

	runInit(t, root)

	for _, name := range []string{
		"AGENTS.md",
		".claude/settings.json",
		".git/hooks/pre-commit",
	} {
		if !present(root, name) {
			t.Errorf("%s was not installed", name)
		}
	}
	if doctor := utilities.Beacon(t, root, "doctor"); doctor.Code != 0 {
		t.Fatalf("doctor: %s%s", doctor.Stdout, doctor.Stderr)
	}
}

func TestInitSkipLeavesTheAgentAlone(t *testing.T) {
	root := goRepository(t, "source/billing")

	runInit(t, root, "--skip", "hooks", "--skip", "precommit")

	if present(root, ".git/hooks/pre-commit") {
		t.Error("precommit was installed despite --skip")
	}
	if !present(root, "AGENTS.md") {
		t.Error("the guide was not installed")
	}
}

func TestInitFinishesASetupThatWasLeftHalfDone(t *testing.T) {
	root := goRepository(t, "source/billing")
	utilities.WriteFile(t, root, configPath, "schema: 1\n")

	result, data := runInit(t, root)

	text := utilities.ReadFile(t, root+"/"+configPath)
	if result.Code != 0 || !data.Existing || len(data.Records) != 0 ||
		!strings.Contains(text, "test-go") || !present(root, "AGENTS.md") {
		t.Fatalf("code %d, data %+v\n%s", result.Code, data, text)
	}
}

func TestInitPreviewChangesNothing(t *testing.T) {
	root := goRepository(t, "source/billing")

	result, data := runInit(t, root, "--preview")

	if result.Code != 0 || !data.Preview || len(data.Records) == 0 {
		t.Fatalf("code %d, data %+v", result.Code, data)
	}
	if present(root, ".beacon") {
		t.Error("preview wrote .beacon")
	}
}

func TestInitTwiceChangesNothing(t *testing.T) {
	root := goRepository(t, "source/billing")
	runInit(t, root)

	result := utilities.BeaconWith(
		t,
		root,
		utilities.Options{Actor: sampleAgent},
		"init",
	)

	if result.Code != 0 ||
		!strings.Contains(result.Stdout, "nothing to change") {
		t.Fatalf("code %d, stdout %s", result.Code, result.Stdout)
	}
}

func TestInitWithoutAKnownStackProposesNothing(t *testing.T) {
	root := newBareRepository(t)
	utilities.WriteFile(t, root, "notes.txt", "hello\n")

	result, data := runInit(t, root)

	envelope := parseEnvelope(t, result.Stdout)
	if result.Code != 0 || len(data.Scan.Stacks) != 0 || data.Proposal != "" {
		t.Fatalf("code %d, data %+v", result.Code, data)
	}
	if !hintContains(envelope.Hint, "no known stack") {
		t.Errorf("hint = %v", envelope.Hint)
	}
}

func TestInitKeepsTenCapabilitiesAndAsksAboutTheRest(t *testing.T) {
	var folders []string
	for index := range 12 {
		folders = append(folders, fmt.Sprintf("source/area%02d", index))
	}
	root := goRepository(t, folders...)

	_, data := runInit(t, root)

	capabilities := 0
	for _, record := range data.Records {
		if record.Type == "capability" {
			capabilities++
		}
	}
	if capabilities != 10 || data.Omitted != 2 {
		t.Fatalf("capabilities %d, omitted %d", capabilities, data.Omitted)
	}
	if last := data.Records[len(data.Records)-1]; last.Type != "question" ||
		!strings.Contains(last.Text, "2 more folders") {
		t.Errorf("last record = %+v", last)
	}
}

func TestInitDoesNotAddRunnersToAProjectThatHasOne(t *testing.T) {
	root := goRepository(t, "source/billing")
	utilities.WriteFile(
		t,
		root,
		configPath,
		"schema: 1\nrunners:\n  custom:\n    run: [make, test]\n",
	)

	runInit(t, root)

	text := utilities.ReadFile(t, root+"/"+configPath)
	if !strings.Contains(text, "custom") || strings.Contains(text, "test-go") {
		t.Fatalf("config = %s", text)
	}
}

func TestInitTextEndsWithTheNextStep(t *testing.T) {
	root := goRepository(t, "source/billing")

	result := utilities.BeaconWith(
		t,
		root,
		utilities.Options{Actor: sampleAgent},
		"init", "--approve",
	)

	lines := strings.Split(strings.TrimSpace(result.Stdout), "\n")
	last := lines[len(lines)-1]
	if result.Code != 0 || lines[0] != "init: set up this repository" ||
		!strings.HasPrefix(last, "next: ") {
		t.Fatalf("code %d, stdout %s", result.Code, result.Stdout)
	}
}

func halfDoneRepository(t *testing.T) string {
	t.Helper()

	root := goRepository(t, "source/billing")
	utilities.WriteFile(t, root, configPath, "schema: 1\n")

	return root
}

func TestStatusNamesTheSetupThatIsMissing(t *testing.T) {
	root := halfDoneRepository(t)

	result := utilities.Beacon(t, root, "status")

	for _, want := range []string{
		"setup: no runner is configured",
		"setup: the guide is not installed",
		"next: run beacon init",
	} {
		if !strings.Contains(result.Stdout, want) {
			t.Errorf("status lacks %q:\n%s", want, result.Stdout)
		}
	}
	if result.Code != 0 {
		t.Errorf("status must inform and exit 0, got %d", result.Code)
	}
}

func TestStatusHasNoSetupLinesOnceInitFinished(t *testing.T) {
	root := halfDoneRepository(t)
	runInit(t, root)

	result := utilities.Beacon(t, root, "status")

	if strings.Contains(result.Stdout, "setup:") {
		t.Errorf("status = %s", result.Stdout)
	}
}

func TestDoctorWarnsAboutAMissingRunnerWithoutFailing(t *testing.T) {
	root := halfDoneRepository(t)

	result := utilities.Beacon(t, root, "doctor", "--json")

	envelope := parseEnvelope(t, result.Stdout)
	if result.Code != 0 ||
		!strings.Contains(result.Stdout, "runner_unconfigured") {
		t.Fatalf("code %d, stdout %s", result.Code, result.Stdout)
	}
	if !hintContains(envelope.Hint, "beacon init") {
		t.Errorf("hint = %v", envelope.Hint)
	}
}

func TestInitOutsideAGitRepositorySaysSo(t *testing.T) {
	root := t.TempDir()
	utilities.WriteFile(t, root, "go.mod", "module sample\n")

	result := utilities.BeaconWith(
		t,
		root,
		utilities.Options{Actor: sampleAgent},
		"init", "--json", "--approve",
	)

	envelope := parseEnvelope(t, result.Stdout)
	if result.Code != 1 || envelope.Error == nil ||
		envelope.Error.Code != "repository_missing" {
		t.Fatalf("code %d, stdout %s", result.Code, result.Stdout)
	}
	if !hintContains(envelope.Hint, "git init") {
		t.Errorf("hint = %v", envelope.Hint)
	}
	if present(root, ".beacon") {
		t.Error("init wrote .beacon outside a repository")
	}
}

func TestInitRepairsAPieceThatWasDeleted(t *testing.T) {
	root := goRepository(t, "source/billing")
	runInit(t, root)
	rule := filepath.Join(root, ".claude", "rules", "beacon-errors.md")
	if err := os.Remove(rule); err != nil {
		t.Fatal(err)
	}

	result := utilities.BeaconWith(
		t,
		root,
		utilities.Options{Actor: sampleAgent},
		"init", "--approve",
	)

	if result.Code != 0 ||
		!strings.Contains(result.Stdout, "installed 1 rule in .claude") ||
		!present(root, ".claude/rules/beacon-errors.md") {
		t.Fatalf("code %d, stdout %s", result.Code, result.Stdout)
	}
}
