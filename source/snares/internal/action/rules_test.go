package action_test

import (
	"context"
	"strings"
	"testing"

	"github.com/ronz204/beacon/source/snares/internal/action"
)

func gitOn() action.RuleSettings {
	return action.RuleSettings{
		Present: true,
		Enabled: []string{"core", "git", "arch"},
		Stacks:  []string{"go"},
	}
}

func problemsOf(settings action.RuleSettings, message string) []string {
	var items []string

	for _, block := range action.CommitMessage(settings, message) {
		items = append(items, block.Items...)
	}

	return items
}

func TestACleanSubjectPasses(t *testing.T) {
	message := "feat(anchor): add go stack-bound pack rules\n\nBody.\n"

	if got := problemsOf(gitOn(), message); len(got) != 0 {
		t.Errorf("problems = %v", got)
	}
}

func TestASubjectOutsideTheVocabularyOrTheLimitsIsBlocked(t *testing.T) {
	over := "feat(anchor): add a very long subject that goes on and on and on"
	cases := map[string]string{
		"feature: add something that is long enough to pass": "type",
		"feat(anchor): add it":                               "characters",
		over:                                                 "characters",
		"feat(anchor): Add go stack-bound pack rules for all":  "lowercase",
		"feat(anchor): add go stack-bound pack rules for all.": "period",
	}

	for message, want := range cases {
		got := strings.Join(problemsOf(gitOn(), message), "|")
		if !strings.Contains(got, want) {
			t.Errorf("%q: problems = %q, want %q", message, got, want)
		}
	}
}

func TestGeneratedAndCommentedMessagesAreLeftAlone(t *testing.T) {
	cases := []string{
		"Merge branch 'main' into feat/x\n",
		"fixup! feat(anchor): add go stack-bound pack rules\n",
		"# Please enter the commit message\nfeat(anchor): add go stack-bound " +
			"pack rules\n",
	}

	for _, message := range cases {
		if got := problemsOf(gitOn(), message); len(got) != 0 {
			t.Errorf("%q: problems = %v", message, got)
		}
	}
}

func TestTheConfiguredLimitsReplaceTheDefaults(t *testing.T) {
	settings := gitOn()
	settings.CommitMin, settings.CommitMax = 20, 30

	if got := problemsOf(settings, "feat(a): add a short one"); len(got) != 0 {
		t.Errorf("problems = %v", got)
	}
}

func TestWithoutTheGitPackOrWithTheRuleSkippedNothingIsChecked(t *testing.T) {
	off := gitOn()
	off.Enabled = []string{"core"}
	skipped := gitOn()
	skipped.Skip = []string{"commit"}

	for _, settings := range []action.RuleSettings{off, skipped, {}} {
		if got := problemsOf(settings, "nonsense"); len(got) != 0 {
			t.Errorf("settings %+v: problems = %v", settings, got)
		}
	}
}

type fakeRules struct {
	settings action.RuleSettings
	added    []action.AddedLine
	branch   string
}

func (f fakeRules) Settings() action.RuleSettings { return f.settings }

func (f fakeRules) Added(context.Context) ([]action.AddedLine, error) {
	return f.added, nil
}

func (f fakeRules) Branch(context.Context) string { return f.branch }

func blocksOf(t *testing.T, rules fakeRules) map[string][]string {
	t.Helper()

	result, err := action.PreCommit{
		Ports: fakePorts{},
		Rules: rules,
	}.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	found := map[string][]string{}
	for _, block := range result.Blocks {
		found[block.Kind] = block.Items
	}

	return found
}

func TestPreCommitBlocksABadBranchAndLongLinesAndDomainBreaks(t *testing.T) {
	long := strings.Repeat("x", 90)
	rules := fakeRules{
		settings: gitOn(),
		branch:   "Fix_Stuff",
		added: []action.AddedLine{
			{Path: "a/b.go", Number: 3, Text: long},
			{Path: "a/b.md", Number: 1, Text: long},
			{Path: "a/internal/domain/order/order_entity.go", Number: 4,
				Text: "\t\"os\""},
			{Path: "a/internal/domain/order/order_entity.go", Number: 9,
				Text: "\tName string `json:\"name\"`"},
			{Path: "a/internal/domain/order/order_entity.go", Number: 12,
				Text: "\tnow := time.Now()"},
			{Path: "a/internal/domain/order/order_entity_test.go", Number: 2,
				Text: "\t\"os\""},
		},
	}

	got := blocksOf(t, rules)

	if len(got[action.BlockBranchName]) == 0 {
		t.Error("the bad branch was not blocked")
	}
	if len(got[action.BlockLongLines]) != 1 {
		t.Errorf("long lines = %v", got[action.BlockLongLines])
	}
	if len(got[action.BlockDomainImports]) != 3 {
		t.Errorf("domain = %v", got[action.BlockDomainImports])
	}
}

func TestAKernelImportAndADefaultBranchPass(t *testing.T) {
	rules := fakeRules{
		settings: gitOn(),
		branch:   "feat/add-skills-and-rules",
		added: []action.AddedLine{{
			Path:   "source/x/internal/domain/order/order_vos.go",
			Number: 3,
			Text:   "\t\"github.com/ronz204/beacon/source/kernel\"",
		}},
	}

	if got := blocksOf(t, rules); len(got) != 0 {
		t.Errorf("blocks = %v", got)
	}
}

func TestTheRulesStaySilentWhenTheirPieceIsSkipped(t *testing.T) {
	settings := gitOn()
	settings.Skip = []string{"branch", "format", "domain"}
	rules := fakeRules{
		settings: settings,
		branch:   "Fix_Stuff",
		added: []action.AddedLine{
			{Path: "a/b.go", Number: 3, Text: strings.Repeat("x", 90)},
		},
	}

	if got := blocksOf(t, rules); len(got) != 0 {
		t.Errorf("blocks = %v", got)
	}
}

func TestAColumnCountsATabAsFour(t *testing.T) {
	text := "\t\t\t\t\t" + strings.Repeat("x", 61)
	rules := fakeRules{
		settings: gitOn(),
		added:    []action.AddedLine{{Path: "a.go", Number: 1, Text: text}},
	}

	if got := blocksOf(t, rules); len(got[action.BlockLongLines]) != 1 {
		t.Errorf("blocks = %v", got)
	}
}

func TestParseAddedKeepsThePathAndTheLineNumber(t *testing.T) {
	diff := strings.Join([]string{
		"diff --git a/x.go b/x.go",
		"--- a/x.go",
		"+++ b/x.go",
		"@@ -3,0 +4,2 @@ func a() {",
		"+first",
		"+second",
		"@@ -9 +12 @@",
		"-old",
		"+third",
	}, "\n")

	got := action.ParseAdded(diff)

	if len(got) != 3 || got[0].Number != 4 || got[1].Number != 5 ||
		got[2].Number != 12 || got[2].Path != "x.go" {
		t.Errorf("added = %+v", got)
	}
}

func TestAMinimumAboveTheDefaultMaximumStaysPossible(t *testing.T) {
	settings := gitOn()
	settings.CommitMin = 60
	subject := "feat(anchor): add the rules of the stack for every pack " +
		"and its agents"

	if got := problemsOf(settings, subject); len(got) != 0 {
		t.Errorf("subject of %d characters: %v", len(subject), got)
	}
}
