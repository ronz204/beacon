package catalog_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ronz204/beacon/source/anchor/internal/action"
	"github.com/ronz204/beacon/source/anchor/internal/agents"
	"github.com/ronz204/beacon/source/anchor/internal/driver/catalog"
)

func sample() fstest.MapFS {
	return fstest.MapFS{
		"rules/plain.md": {Data: []byte("---\n---\n# Plain\n")},
		"rules/limit.md.tmpl": {
			Data: []byte("---\n---\nlanguage {{.Language.Code}}\n"),
		},
		"rules/notes.txt":       {Data: []byte("not a rule")},
		"skills/alpha/SKILL.md": {Data: []byte("---\n---\n# Alpha\n")},
	}
}

func names(pieces []agents.Piece) []string {
	found := make([]string, 0, len(pieces))
	for _, piece := range pieces {
		found = append(found, string(piece.Kind)+"/"+piece.Name)
	}

	return found
}

func codeOf(t *testing.T, err error) action.InstallCode {
	t.Helper()

	var failure action.InstallError
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v", err)
	}

	return failure.Code
}

func TestEverythingReturnsTheRulesThenTheSkills(t *testing.T) {
	pieces, err := catalog.New(sample()).Everything(catalog.DefaultBinding())
	if err != nil {
		t.Fatal(err)
	}

	got := names(pieces)
	want := []string{"rule/limit", "rule/plain", "skill/alpha"}
	if len(got) != len(want) {
		t.Fatalf("pieces = %v", got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Errorf("pieces = %v, want %v", got, want)
		}
	}
}

func TestTemplatesAreRenderedWithTheBinding(t *testing.T) {
	binding := catalog.DefaultBinding()
	binding.Language.Code = "es"

	pieces, err := catalog.New(sample()).Everything(binding)
	if err != nil {
		t.Fatal(err)
	}

	if pieces[0].Content != "---\n---\nlanguage es\n" {
		t.Errorf("content = %q", pieces[0].Content)
	}
}

func TestSkippingAPieceLeavesItOut(t *testing.T) {
	pieces, err := catalog.New(sample()).Select(
		[]string{"plain"}, catalog.DefaultBinding(),
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range names(pieces) {
		if name == "rule/plain" {
			t.Errorf("plain was not skipped: %v", names(pieces))
		}
	}
	if len(pieces) != 2 {
		t.Errorf("pieces = %v", names(pieces))
	}
}

func TestSkippingAnUnknownPieceIsRejected(t *testing.T) {
	_, err := catalog.New(sample()).Select(
		[]string{"nope"}, catalog.DefaultBinding(),
	)

	if codeOf(t, err) != action.PieceUnknown {
		t.Errorf("err = %v", err)
	}
}

func TestATemplateWithAnUnknownKeyIsAnAssetFailure(t *testing.T) {
	source := fstest.MapFS{
		"rules/broken.md.tmpl": {Data: []byte("---\n---\n{{.Nope}}\n")},
	}

	_, err := catalog.New(source).Everything(catalog.DefaultBinding())
	if codeOf(t, err) != action.AssetInvalid {
		t.Errorf("err = %v", err)
	}
}

func TestRenderedPiecesAlwaysUseLineFeeds(t *testing.T) {
	source := fstest.MapFS{
		"rules/plain.md": {Data: []byte("---\r\n---\r\n# Plain\r\n")},
		"rules/limit.md.tmpl": {
			Data: []byte("---\r\n---\r\nlanguage {{.Language.Code}}\r\n"),
		},
	}

	pieces, err := catalog.New(source).Everything(catalog.DefaultBinding())
	if err != nil {
		t.Fatal(err)
	}

	for _, piece := range pieces {
		if strings.Contains(piece.Content, "\r") {
			t.Errorf("%s kept a carriage return", piece.Name)
		}
	}
}

func TestTheOldSkillsAreListedAsSuperseded(t *testing.T) {
	old := catalog.New(sample()).Superseded()

	if len(old) != 3 || old[0].Name != "finish" {
		t.Errorf("superseded = %v", names(old))
	}
}
