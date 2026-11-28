package integration_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

type installData struct {
	Preview     bool `json:"preview"`
	Uninstall   bool `json:"uninstall"`
	Initialized bool `json:"initialized"`
	Changes     []struct {
		Path   string   `json:"path"`
		Action string   `json:"action"`
		Parts  []string `json:"parts"`
	} `json:"changes"`
	Skipped  []string `json:"skipped"`
	Recorded bool     `json:"recorded"`
	Kept     []struct {
		Path string `json:"path"`
	} `json:"kept"`
}

func runInstall(t *testing.T, root string, args ...string) installData {
	t.Helper()

	arguments := append([]string{"install", "--json"}, args...)
	result := utilities.Beacon(t, root, arguments...)
	if result.Code != 0 {
		t.Fatalf("exit %d: %s%s", result.Code, result.Stdout, result.Stderr)
	}

	var data installData
	decodeData(t, result.Stdout, &data)

	return data
}

func TestInstallPreviewListsTheFilesAndWritesNothing(t *testing.T) {
	root := newBareRepository(t)

	data := runInstall(t, root, "--preview")

	if !data.Preview || len(data.Changes) < 6 {
		t.Fatalf("data = %+v", data)
	}
	if present(root, "AGENTS.md") || present(root, ".gitattributes") {
		t.Error("preview wrote files")
	}
}

func TestInstallCreatesTheGuideAndTheLineEndingRule(t *testing.T) {
	root := newBareRepository(t)

	runInstall(t, root)

	guide := utilities.ReadFile(t, filepath.Join(root, "AGENTS.md"))
	if !strings.Contains(guide, "beacon brief") {
		t.Errorf("AGENTS.md = %q", guide)
	}

	attributes := utilities.ReadFile(t, filepath.Join(root, ".gitattributes"))
	if !strings.Contains(attributes, ".beacon/** text eol=lf") {
		t.Errorf(".gitattributes = %q", attributes)
	}
}

func TestInstallTwiceChangesNothing(t *testing.T) {
	root := newBareRepository(t)

	runInstall(t, root)
	data := runInstall(t, root)

	if len(data.Changes) != 0 {
		t.Errorf("second install changed %+v", data.Changes)
	}
}

func TestUninstallLeavesTheRepositoryAsItWas(t *testing.T) {
	root := newBareRepository(t)
	utilities.WriteFile(t, root, "AGENTS.md", "# Mine\n")

	runInstall(t, root)
	data := runInstall(t, root, "--uninstall")

	if !data.Uninstall || len(data.Changes) < 6 {
		t.Fatalf("data = %+v", data)
	}
	if utilities.ReadFile(t, filepath.Join(root, "AGENTS.md")) != "# Mine\n" {
		t.Error("AGENTS.md was not restored")
	}
	if present(root, ".gitattributes") {
		t.Error(".gitattributes should have been deleted")
	}
}

func TestInstallKeepsACopyOfWhatItChanges(t *testing.T) {
	root := newBareRepository(t)
	utilities.WriteFile(t, root, "AGENTS.md", "# Mine\n")

	runInstall(t, root)

	matches, err := filepath.Glob(filepath.Join(
		root, ".git", "beacon", "backups", "*", "AGENTS.md",
	))
	if err != nil || len(matches) != 1 {
		t.Fatalf("backups = %v, err %v", matches, err)
	}
	if utilities.ReadFile(t, matches[0]) != "# Mine\n" {
		t.Error("the backup is not the original file")
	}
}

func TestInstallSkipHooksReportsWhatItLeftOut(t *testing.T) {
	root := newBareRepository(t)

	data := runInstall(t, root, "--preview", "--skip", "hooks")

	if len(data.Skipped) != 2 {
		t.Errorf("skipped = %v", data.Skipped)
	}
}

func TestInstallRejectsAnUnknownSkipPiece(t *testing.T) {
	root := newBareRepository(t)

	result := utilities.Beacon(t, root, "install", "--json", "--skip", "x")

	if result.Code != 1 || !strings.Contains(result.Stdout, "piece_unknown") {
		t.Errorf("exit %d: %s", result.Code, result.Stdout)
	}
}

func TestInstallPointsToTheNextStepWithoutBeacon(t *testing.T) {
	root := newBareRepository(t)

	result := utilities.Beacon(t, root, "install", "--json", "--preview")
	envelope := parseEnvelope(t, result.Stdout)

	if !hintContains(envelope.Hint, ".beacon/config.yaml") {
		t.Errorf("hint = %v", envelope.Hint)
	}

	initialized := utilities.NewRepository(t)
	result = utilities.Beacon(t, initialized, "install", "--json", "--preview")

	if parseEnvelope(t, result.Stdout).Hint != nil {
		t.Error("an initialized project should not get the hint")
	}
}

func TestInstallOutsideAGitRepositoryFails(t *testing.T) {
	result := utilities.Beacon(t, t.TempDir(), "install", "--json")

	if result.Code != 1 || !strings.Contains(result.Stdout, "history_failed") {
		t.Errorf("exit %d: %s", result.Code, result.Stdout)
	}
}

func TestInstallPreviewTextNamesTheFilesAndTheirLines(t *testing.T) {
	root := newBareRepository(t)

	result := utilities.Beacon(t, root, "install", "--preview")

	for _, want := range []string{
		"preview: nothing was written",
		"would create AGENTS.md (guide)",
		"would create .gitattributes (attributes)",
		"  + .beacon/** text eol=lf",
		"hint: create .beacon/config.yaml with schema: 1",
	} {
		if !strings.Contains(result.Stdout, want) {
			t.Errorf("missing %q in:\n%s", want, result.Stdout)
		}
	}
}

func TestInstallDoesNotDuplicateTheLineEndingRuleWrittenByHand(t *testing.T) {
	root := newBareRepository(t)
	utilities.WriteFile(
		t,
		root,
		".gitattributes",
		".beacon/** text eol=lf linguist-generated\n"+
			".claude/rules/beacon-*.md text eol=lf\n"+
			".claude/skills/beacon-*/SKILL.md text eol=lf\n",
	)

	data := runInstall(t, root)

	for _, change := range data.Changes {
		if change.Path == ".gitattributes" {
			t.Errorf(".gitattributes should be left alone: %+v", change)
		}
	}
}

func TestInstallOverAnOldGuideOnlyReplacesTheGuideBlock(t *testing.T) {
	root := newBareRepository(t)
	runInstall(t, root)
	path := filepath.Join(root, "AGENTS.md")
	current := utilities.ReadFile(t, path)
	utilities.WriteFile(t, root, "AGENTS.md", strings.Replace(
		current,
		"beacon attest",
		"beacon old",
		1,
	))

	data := runInstall(t, root)

	if len(data.Changes) != 1 || data.Changes[0].Path != "AGENTS.md" {
		t.Fatalf("changes = %+v", data.Changes)
	}
	if utilities.ReadFile(t, path) != current {
		t.Error("the guide block was not restored")
	}
}

const recordRule = ".claude/rules/beacon-record.md"

func TestInstallWritesTheCoreRulesByDefaultAndUninstallRemovesThem(
	t *testing.T,
) {
	root := newBareRepository(t)

	runInstall(t, root)
	rule := utilities.ReadFile(t, filepath.Join(root, recordRule))

	if !strings.HasPrefix(rule, "---\nbeacon: ") {
		t.Errorf("the rule has no stamp: %q", rule)
	}
	if !strings.Contains(rule, "paths:") {
		t.Errorf("the rule lost its paths: %q", rule)
	}

	runInstall(t, root, "--uninstall")

	if present(root, recordRule) {
		t.Error("uninstall left the rule")
	}
}

func TestInstallSkipsARuleByName(t *testing.T) {
	root := newBareRepository(t)

	data := runInstall(t, root, "--skip", "record")

	if present(root, recordRule) {
		t.Error("--skip record still wrote the rule")
	}
	if len(data.Skipped) != 1 || data.Skipped[0] != "record" {
		t.Errorf("skipped = %v", data.Skipped)
	}
}

func TestInstallRejectsAnUnknownPack(t *testing.T) {
	root := newBareRepository(t)

	result := utilities.Beacon(t, root, "install", "--json", "--pack", "nope")

	if result.Code != 1 || !strings.Contains(result.Stdout, "pack_unknown") {
		t.Errorf("exit %d: %s", result.Code, result.Stdout)
	}
	if present(root, "AGENTS.md") {
		t.Error("a failed install wrote files")
	}
}

func TestInstallKeepsARuleEditedByHand(t *testing.T) {
	root := newBareRepository(t)
	runInstall(t, root)

	original := utilities.ReadFile(t, filepath.Join(root, recordRule))
	edited := original + "- mine\n"
	utilities.WriteFile(t, root, recordRule, edited)

	data := runInstall(t, root)
	again := utilities.ReadFile(t, filepath.Join(root, recordRule))

	if again != edited {
		t.Error("an edited rule was overwritten")
	}
	if len(data.Kept) != 1 || data.Kept[0].Path != recordRule {
		t.Errorf("kept = %+v", data.Kept)
	}
}

const configFile = ".beacon/config.yaml"

func configText(t *testing.T, root string) string {
	t.Helper()

	return utilities.ReadFile(t, filepath.Join(root, configFile))
}

func TestInstallAsksForAYesBeforeRecordingThePacks(t *testing.T) {
	root := utilities.NewRepository(t)
	before := configText(t, root)

	result := utilities.Beacon(t, root, "install", "--json")

	if result.Code != 2 || !strings.Contains(result.Stdout, "packs_changed") {
		t.Fatalf("exit %d: %s", result.Code, result.Stdout)
	}
	if configText(t, root) != before {
		t.Error("the config changed without a yes")
	}
	if present(root, "AGENTS.md") {
		t.Error("files were written without the yes")
	}
}

func TestInstallRecordsThePacksWithTheYesAndThenNeedsNone(t *testing.T) {
	root := utilities.NewRepository(t)

	first := runInstall(t, root, "--approve")
	text := configText(t, root)

	section := "packs:\n  enabled: [core]\n"

	if !first.Recorded || !strings.Contains(text, section) {
		t.Errorf("recorded = %v, config:\n%s", first.Recorded, text)
	}
	if !strings.Contains(text, "language:\n    code: en\n") {
		t.Errorf("config:\n%s", text)
	}
	if !present(root, recordRule) {
		t.Error("the rule was not installed")
	}

	second := runInstall(t, root)

	if second.Recorded || len(second.Changes) != 0 {
		t.Errorf("second install: %+v", second)
	}
}

func TestAPersonAtTheTerminalGivesTheYesByRunningInstall(t *testing.T) {
	root := utilities.NewRepository(t)

	result := utilities.BeaconWith(
		t,
		root,
		utilities.Options{Actor: "human:jane"},
		"install",
		"--json",
	)

	if result.Code != 0 {
		t.Fatalf("exit %d: %s", result.Code, result.Stdout)
	}
	if !strings.Contains(configText(t, root), "human:jane") {
		t.Errorf("the yes was not sealed:\n%s", configText(t, root))
	}
}

func TestSkipIsRecordedAndRetiresTheInstalledRule(t *testing.T) {
	root := utilities.NewRepository(t)
	runInstall(t, root, "--approve")

	runInstall(t, root, "--approve", "--skip", "record")

	if present(root, recordRule) {
		t.Error("the skipped rule is still installed")
	}
	if !strings.Contains(configText(t, root), "skip: [record]") {
		t.Errorf("config:\n%s", configText(t, root))
	}
}

func TestInstallPreviewDoesNotRecordThePacks(t *testing.T) {
	root := utilities.NewRepository(t)
	before := configText(t, root)

	result := utilities.Beacon(t, root, "install", "--preview")

	if !strings.Contains(result.Stdout, "would record packs in "+configFile) {
		t.Errorf("stdout:\n%s", result.Stdout)
	}
	if configText(t, root) != before || present(root, "AGENTS.md") {
		t.Error("the preview wrote something")
	}
}

func TestAnUnknownPackFailsBeforeTheConfigChanges(t *testing.T) {
	root := utilities.NewRepository(t)
	before := configText(t, root)

	result := utilities.Beacon(
		t, root, "install", "--json", "--approve", "--pack", "nope",
	)

	if result.Code != 1 || !strings.Contains(result.Stdout, "pack_unknown") {
		t.Errorf("exit %d: %s", result.Code, result.Stdout)
	}
	if configText(t, root) != before {
		t.Error("the config changed for an unknown pack")
	}
}

func TestUninstallKeepsThePacksAndInstallBringsThemBack(t *testing.T) {
	root := utilities.NewRepository(t)
	runInstall(t, root, "--approve")

	runInstall(t, root, "--uninstall")

	kept := strings.Contains(configText(t, root), "packs:")
	left := present(root, recordRule)

	if left || !kept {
		t.Fatalf("rule left: %v, packs kept: %v", left, kept)
	}

	runInstall(t, root)

	if !present(root, recordRule) {
		t.Error("install did not bring the rule back")
	}
}

func TestInstallRecordsTheStacksItDetects(t *testing.T) {
	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")

	runInstall(t, root, "--approve")

	if !strings.Contains(configText(t, root), "stacks: [go]") {
		t.Errorf("config:\n%s", configText(t, root))
	}
}

func TestInstallScopesTheRulesToTheStackAndLeavesGitAlwaysOn(t *testing.T) {
	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")

	runInstall(t, root, "--approve", "--pack", "core", "--pack", "git")

	frugal := utilities.ReadFile(
		t, filepath.Join(root, ".claude/rules/beacon-frugal.md"),
	)
	commit := utilities.ReadFile(
		t, filepath.Join(root, ".claude/rules/beacon-commit.md"),
	)

	if !strings.Contains(frugal, `- "**/*.go"`) {
		t.Errorf("frugal is not scoped to Go:\n%s", frugal)
	}
	if strings.Contains(commit, "paths:") {
		t.Errorf("commit must load always:\n%s", commit)
	}
	if !strings.Contains(commit, "between 40 and 50") {
		t.Errorf("commit lost its limits:\n%s", commit)
	}
}

func TestTheGoRulesNeedTheGoStackAndArchNeedsItsPack(t *testing.T) {
	bare := newBareRepository(t)
	runInstall(t, bare, "--approve", "--pack", "core", "--pack", "arch")

	for _, name := range []string{"format", "errors", "domain"} {
		if present(bare, ".claude/rules/beacon-"+name+".md") {
			t.Errorf("%s installed without the go stack", name)
		}
	}

	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")
	runInstall(t, root, "--approve")

	if !present(root, ".claude/rules/beacon-format.md") {
		t.Error("format missing with the go stack")
	}
	if present(root, ".claude/rules/beacon-domain.md") {
		t.Error("domain installed without the arch pack")
	}

	runInstall(t, root, "--approve", "--pack", "core", "--pack", "arch")

	if !present(root, ".claude/rules/beacon-domain.md") {
		t.Error("domain missing with the arch pack")
	}
}

func TestTwoLanguagesGetOneRulePerLanguageWithASuffix(t *testing.T) {
	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")
	utilities.WriteFile(t, root, "pyproject.toml", "[project]\n")

	runInstall(t, root, "--approve")

	for _, name := range []string{"format-go", "format-py", "errors-go"} {
		if !present(root, ".claude/rules/beacon-"+name+".md") {
			t.Errorf("%s missing", name)
		}
	}
	if present(root, ".claude/rules/beacon-format.md") {
		t.Error("the plain name is left beside the suffixed ones")
	}

	runInstall(t, root, "--uninstall")

	if present(root, ".claude/rules/beacon-format-go.md") {
		t.Error("uninstall left a language rule")
	}
}

func TestAddingALanguageRenamesTheRuleAndDroppingItBringsTheNameBack(
	t *testing.T,
) {
	root := utilities.NewRepository(t)
	utilities.WriteFile(t, root, "go.mod", "module sample\n")
	runInstall(t, root, "--approve")

	if !present(root, ".claude/rules/beacon-format.md") {
		t.Fatal("one language must keep the plain name")
	}

	grown := strings.Replace(
		configText(t, root), "stacks: [go]", "stacks: [go, python]", 1,
	)
	utilities.WriteFile(t, root, ".beacon/config.yaml", grown)
	runInstall(t, root, "--approve")

	if present(root, ".claude/rules/beacon-format.md") ||
		!present(root, ".claude/rules/beacon-format-py.md") {
		t.Error("the rule was not renamed per language")
	}

	shrunk := strings.Replace(
		configText(t, root), "stacks: [go, python]", "stacks: [python]", 1,
	)
	utilities.WriteFile(t, root, ".beacon/config.yaml", shrunk)
	runInstall(t, root, "--approve")

	if !present(root, ".claude/rules/beacon-format.md") ||
		present(root, ".claude/rules/beacon-format-go.md") ||
		present(root, ".claude/rules/beacon-format-py.md") {
		t.Error("the plain name did not come back")
	}
}

func TestUninstallRemovesTheSkillFoldersToo(t *testing.T) {
	root := newBareRepository(t)

	runInstall(t, root)
	if !present(root, ".claude/skills/beacon-elicit/SKILL.md") {
		t.Fatal("the skill was not installed")
	}

	runInstall(t, root, "--uninstall")

	if present(root, ".claude/skills/beacon-elicit") {
		t.Error("uninstall left the skill folder")
	}
}

func commandNames(t *testing.T, root string) []string {
	t.Helper()

	help := utilities.Beacon(t, root, "--help").Stdout
	_, listing, found := strings.Cut(help, "Available Commands:\n")
	if !found {
		t.Fatalf("no command list in:\n%s", help)
	}

	var names []string
	for line := range strings.SplitSeq(listing, "\n") {
		if strings.TrimSpace(line) == "" {
			break
		}

		names = append(names, strings.Fields(line)[0])
	}

	return names
}

func TestNoInstalledSkillIsNamedLikeABeaconCommand(t *testing.T) {
	root := newBareRepository(t)
	commands := commandNames(t, root)

	data := runInstall(t, root, "--preview")

	skills := 0
	for _, change := range data.Changes {
		name, found := strings.CutPrefix(change.Path, ".claude/skills/beacon-")
		if !found {
			continue
		}

		skills++
		name = strings.TrimSuffix(name, "/SKILL.md")
		if slices.Contains(commands, name) {
			t.Errorf("skill %s collides with a command", name)
		}
	}
	if skills == 0 || len(commands) < 10 {
		t.Errorf("skills %d, commands %v", skills, commands)
	}
}

func TestTheGitPackDeniesPushAndPullInTheSettings(t *testing.T) {
	root := newBareRepository(t)

	runInstall(t, root)
	plain := utilities.ReadFile(t, filepath.Join(root, settingsFile))
	if strings.Contains(plain, "git push") {
		t.Errorf("core alone denied git:\n%s", plain)
	}

	runInstall(t, root, "--pack", "git")
	settings := utilities.ReadFile(t, filepath.Join(root, settingsFile))
	if !strings.Contains(settings, "Bash(git push *)") {
		t.Errorf("git push is not denied:\n%s", settings)
	}

	runInstall(t, root, "--uninstall")
	if present(root, settingsFile) {
		t.Error("uninstall left the settings")
	}
}

const settingsFile = ".claude/settings.json"
