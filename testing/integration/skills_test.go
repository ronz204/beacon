package integration_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

type skillsEnvelope struct {
	Signals []signal `json:"signals"`
	Skills  []string `json:"skills"`
}

func briefSkills(t *testing.T, root string) skillsEnvelope {
	t.Helper()

	result := utilities.Beacon(t, root, "brief", "--json")

	var parsed skillsEnvelope
	if err := json.Unmarshal([]byte(result.Stdout), &parsed); err != nil {
		t.Fatalf("invalid json %q: %v", result.Stdout, err)
	}

	return parsed
}

func hasKind(signals []signal, kind string) bool {
	for _, found := range signals {
		if found.Kind == kind {
			return true
		}
	}

	return false
}

func TestASignalNamesItsSkillOnlyWhenTheSkillIsInstalled(t *testing.T) {
	root := utilities.NewRepository(t)

	before := briefSkills(t, root)
	if !hasKind(before.Signals, "blocked") {
		t.Fatalf("the fixture has no blocked signal: %+v", before.Signals)
	}
	if len(before.Skills) != 0 {
		t.Errorf("skills named before install: %v", before.Skills)
	}

	utilities.Beacon(t, root, "install", "--approve")

	after := briefSkills(t, root)
	if len(after.Skills) == 0 ||
		!strings.Contains(after.Skills[0], "beacon-sphinx") {
		t.Errorf("skills = %v", after.Skills)
	}

	text := utilities.Beacon(t, root, "brief").Stdout
	if !strings.Contains(text, "skill: beacon-sphinx") {
		t.Errorf("the text output lacks the skill line:\n%s", text)
	}
}

func TestDoctorWarnsOfMissingAndEditedPackPieces(t *testing.T) {
	root := utilities.NewRepository(t)
	utilities.Beacon(t, root, "install", "--approve")

	clean := utilities.Beacon(t, root, "doctor")
	if clean.Code != 0 || strings.Contains(clean.Stdout, "piece_") {
		t.Fatalf("doctor after install: %+v", clean)
	}

	rule := ".claude/rules/beacon-frugal.md"
	utilities.WriteFile(t, root, rule, utilities.ReadFile(
		t, root+"/"+rule,
	)+"- mine\n")
	removeSkill(t, root, "beacon-hermes")

	result := utilities.Beacon(t, root, "doctor")

	if result.Code != 0 {
		t.Fatalf("a warning must not fail doctor: %+v", result)
	}
	for _, want := range []string{"piece_edited", "piece_missing"} {
		if !strings.Contains(result.Stdout, want) {
			t.Errorf("missing %s in:\n%s", want, result.Stdout)
		}
	}
}

func removeSkill(t *testing.T, root, name string) {
	t.Helper()

	folder := filepath.Join(root, ".claude", "skills", name)
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
}

func TestACapabilityWithOnlyProposedPromisesPointsToElicit(t *testing.T) {
	root := utilities.NewRepository(t)
	utilities.Beacon(t, root, "install", "--approve")

	payload := `{"type":"capability","record":{"name":"Rounding",` +
		`"intent":"Totals round to whole cents.",` +
		`"promises":[{"text":"A basket of 10001 cents is charged 9001.",` +
		`"check":{"manual":"Open the basket and read the total"},` +
		`"status":"proposed"}]}}`

	saved := record(t, root, sampleAgent, payload)
	after := briefSkills(t, root)

	if saved.Code != 0 || !hasKind(after.Signals, "unshaped") {
		t.Fatalf("saved %+v, signals %+v", saved, after.Signals)
	}
	if hasKind(after.Signals, "no_goal") {
		t.Errorf("the project has a goal: %+v", after.Signals)
	}

	pointed := false
	for _, line := range after.Skills {
		pointed = pointed || strings.Contains(line, "not shaped yet")
	}
	if !pointed {
		t.Errorf("skills = %v", after.Skills)
	}
}
