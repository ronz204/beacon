package handle

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ronz204/beacon/source/anchor"
	"github.com/ronz204/beacon/source/router/internal/output"
	"github.com/spf13/cobra"
)

func TestConfirmedAcceptsOnlyAYes(t *testing.T) {
	cases := map[string]bool{
		"y\n":   true,
		"YES\n": true,
		"n\n":   false,
		"\n":    false,
		"":      false,
		"maybe": false,
	}

	for input, want := range cases {
		command := &cobra.Command{}
		command.SetIn(strings.NewReader(input))
		printer := &output.Printer{Stdout: &bytes.Buffer{}}

		if got := confirmed(command, printer, []string{"plan"}); got != want {
			t.Errorf("confirmed(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestConfirmedShowsThePlanBeforeAsking(t *testing.T) {
	var stdout bytes.Buffer
	command := &cobra.Command{}
	command.SetIn(strings.NewReader("n\n"))

	confirmed(command, &output.Printer{Stdout: &stdout}, []string{"stack: go"})

	if text := stdout.String(); !strings.HasPrefix(text, "stack: go\n") ||
		!strings.HasSuffix(text, promptText) {
		t.Errorf("stdout = %q", text)
	}
}

func TestGroupChangesCountsRulesAndSkills(t *testing.T) {
	changes := []anchor.ChangeView{
		{Path: "AGENTS.md", Parts: []string{"guide"}},
		{Path: ".claude/rules/a.md", Parts: []string{"rule"}},
		{Path: ".claude/rules/b.md", Parts: []string{"rule"}},
		{Path: ".claude/skills/c/SKILL.md", Parts: []string{"skill"}},
	}

	files, rules, skills := groupChanges(changes)

	if len(files) != 1 || files[0] != "AGENTS.md" || rules != 2 || skills != 1 {
		t.Errorf("files %v, rules %d, skills %d", files, rules, skills)
	}
}

func TestPluralNamesOneAndMany(t *testing.T) {
	if got := plural(1, "capability", "capabilities"); got != "1 capability" {
		t.Errorf("one = %q", got)
	}
	if got := plural(3, "capability", "capabilities"); got != "3 capabilities" {
		t.Errorf("many = %q", got)
	}
}

func TestChangeSummaryNamesEachActionAndCountsPieces(t *testing.T) {
	changes := []anchor.ChangeView{
		{Path: "AGENTS.md", Action: "update", Parts: []string{"guide"}},
		{Path: ".claude/rules/a.md", Action: "create", Parts: []string{"rule"}},
		{Path: ".claude/skills/b", Action: "update", Parts: []string{"skill"}},
		{Path: ".claude/skills/c", Action: "update", Parts: []string{"skill"}},
	}

	got := strings.Join(changeSummary(changes, planVerbs), "\n")

	want := "install 1 rule in .claude\n" +
		"update AGENTS.md\n" +
		"update 2 skills in .claude"
	if got != want {
		t.Errorf("summary = %q, want %q", got, want)
	}
}
