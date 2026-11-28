package benchmark_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/benchmark"
	"github.com/ronz204/beacon/testing/utilities"
)

func TestConditionsInstallWhatTheProtocolSays(t *testing.T) {
	beacon := beaconIn(t)
	task := task(t, "add-total")

	cases := map[benchmark.Condition]struct {
		settings bool
		starts   int
		edits    int
	}{
		benchmark.ConditionWithout:    {false, 0, 0},
		benchmark.ConditionGuide:      {true, 0, 0},
		benchmark.ConditionFull:       {true, 2, 1},
		benchmark.ConditionNoReinject: {true, 1, 0},
		benchmark.ConditionCatalog:      {true, 2, 1},
	}

	for condition, want := range cases {
		directory := t.TempDir()
		err := benchmark.Prepare(directory, task, condition, beacon)
		if err != nil {
			t.Fatalf("%s: %v", condition, err)
		}

		path := filepath.Join(directory, ".claude", "settings.json")
		_, statErr := os.Stat(path)
		if (statErr == nil) != want.settings {
			t.Errorf("%s: settings present = %v", condition, statErr == nil)
		}
		if !want.settings {
			continue
		}

		text := utilities.ReadFile(t, path)
		gotStarts := strings.Count(text, "beacon hook start")
		gotEdits := strings.Count(text, "beacon hook edit")
		if gotStarts != want.starts || gotEdits != want.edits {
			t.Errorf("%s: start hooks %d, edit hooks %d",
				condition, gotStarts, gotEdits)
		}
	}
}

func TestThePreparedRepositoryIsHealthy(t *testing.T) {
	beacon := beaconIn(t)
	directory := t.TempDir()

	err := benchmark.Prepare(
		directory, task(t, "add-total"), benchmark.ConditionFull, beacon,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := beacon(directory, "doctor"); err != nil {
		t.Errorf("doctor: %v", err)
	}
}

func installedPieces(t *testing.T, directory string) []string {
	t.Helper()

	var found []string
	for _, folder := range []string{"rules", "skills"} {
		pattern := filepath.Join(directory, ".claude", folder, "beacon-*")
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}

		found = append(found, matches...)
	}

	return found
}

func TestOnlyConditionEInstallsTheCatalogPieces(t *testing.T) {
	beacon := beaconIn(t)

	for _, condition := range benchmark.Conditions() {
		directory := t.TempDir()
		err := benchmark.Prepare(
			directory, task(t, "add-total"), condition, beacon,
		)
		if err != nil {
			t.Fatalf("%s: %v", condition, err)
		}

		got := len(installedPieces(t, directory))
		if (condition == benchmark.ConditionCatalog) != (got > 0) {
			t.Errorf("%s installed %d pieces", condition, got)
		}
	}
}

func TestAnAblationLeavesOutOnePieceOfConditionE(t *testing.T) {
	beacon := beaconIn(t)
	full := t.TempDir()
	ablated := t.TempDir()
	chosen := task(t, "add-total")

	if err := benchmark.Prepare(
		full, chosen, benchmark.ConditionCatalog, beacon,
	); err != nil {
		t.Fatal(err)
	}
	if err := benchmark.Prepare(
		ablated, chosen, benchmark.Condition("E-refute"), beacon,
	); err != nil {
		t.Fatal(err)
	}

	if len(installedPieces(t, full))-len(installedPieces(t, ablated)) != 1 {
		t.Error("the ablation must leave out exactly one piece")
	}
	if _, err := os.Stat(
		filepath.Join(ablated, ".claude", "skills", "beacon-refute"),
	); err == nil {
		t.Error("the ablated skill was installed")
	}
}

func TestAnUnknownConditionFails(t *testing.T) {
	if _, err := benchmark.Condition("Z").InstallArgs(); err == nil {
		t.Error("Z must be unknown")
	}
}

func TestTheSignalTasksPointToTheirSkillOnlyWithThePacks(t *testing.T) {
	beacon := beaconIn(t)

	cases := map[string]string{
		"blocked-ask": "beacon-elicit",
		"red-fix":     "beacon-locate",
	}

	for name, skill := range cases {
		for _, condition := range []benchmark.Condition{
			benchmark.ConditionFull,
			benchmark.ConditionCatalog,
		} {
			directory := t.TempDir()
			chosen := task(t, name)

			if err := benchmark.Prepare(
				directory, chosen, condition, beacon,
			); err != nil {
				t.Fatal(err)
			}

			brief, err := beacon(directory, "brief")
			if err != nil {
				t.Fatal(err)
			}

			pointed := strings.Contains(brief, skill)
			if pointed != (condition == benchmark.ConditionCatalog) {
				t.Errorf("%s %s: pointed = %v", name, condition, pointed)
			}
		}
	}
}
