package assets_test

import (
	"strings"
	"testing"

	"github.com/ronz204/beacon/source/anchor/internal/assets"
)

const guideLimit = 60

func TestTheGuideStaysShortAndKnowsTheCommandsItMustName(t *testing.T) {
	lines := strings.Count(assets.Method, "\n") + 1

	if lines >= guideLimit {
		t.Errorf("the guide has %d lines", lines)
	}
	for _, want := range []string{
		"beacon record --file",
		"beacon attest",
		"--approve",
		"Exit code 2",
	} {
		if !strings.Contains(assets.Method, want) {
			t.Errorf("the guide does not mention %q", want)
		}
	}
}

func TestTheGuideOffersThreeWaysToSetTheGoal(t *testing.T) {
	for _, want := range []string{"no_goal", "document", "/beacon-sphinx"} {
		if !strings.Contains(assets.Method, want) {
			t.Errorf("the guide does not mention %q", want)
		}
	}
}

func TestSphinxStartsFromADocument(t *testing.T) {
	data, err := assets.Common.ReadFile("common/skills/sphinx/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}

	text := string(data)
	if !strings.Contains(text, "## Start from a document") ||
		!strings.Contains(text, "after the person's yes") {
		t.Errorf("sphinx lacks the document entry:\n%s", text)
	}
}
