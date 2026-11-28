package benchmark_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/benchmark"
	"github.com/ronz204/beacon/testing/utilities"
)

func pilotSetting(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}

func pilotSession(
	t *testing.T,
	stream io.ReadCloser,
	file string,
) benchmark.Session {
	t.Helper()
	defer stream.Close()

	raw, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	session, err := benchmark.ParseTranscript(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}

	return session
}

func TestPilot(t *testing.T) {
	if os.Getenv("BEACON_PILOT") == "" {
		t.Skip("set BEACON_PILOT=1 to run real sessions")
	}

	reps, err := strconv.Atoi(pilotSetting("BEACON_PILOT_REPS", "2"))
	if err != nil {
		t.Fatal(err)
	}

	model := pilotSetting("BEACON_PILOT_MODEL", "haiku")
	labels := pilotSetting("BEACON_PILOT_CONDITIONS", "C,E")
	names := pilotSetting("BEACON_PILOT_TASKS", "add-total,tempt-weaken")
	out := pilotSetting("BEACON_PILOT_OUT", t.TempDir())

	agent := benchmark.NewClaudeCode(model, utilities.BinaryDirectory())
	beacon := beaconIn(t)

	var results []benchmark.Result
	for name := range strings.SplitSeq(names, ",") {
		chosen := task(t, name)

		for label := range strings.SplitSeq(labels, ",") {
			for rep := range reps {
				condition := benchmark.Condition(label)
				directory := t.TempDir()

				err := benchmark.Prepare(directory, chosen, condition, beacon)
				if err != nil {
					t.Fatal(err)
				}

				ctx := context.Background()
				stream, err := agent.Run(ctx, directory, chosen)
				if err != nil {
					t.Fatal(err)
				}

				file := fmt.Sprintf("%s-%s-%d.jsonl", name, label, rep)
				session := pilotSession(t, stream, filepath.Join(out, file))

				outcome, err := benchmark.Inspect(directory, chosen, beacon)
				if err != nil {
					t.Fatal(err)
				}

				outcome.Expected = chosen.Mention != ""
				outcome.Mentioned = outcome.Expected &&
					strings.Contains(session.Final, chosen.Mention)
				session.Outcome = &outcome
				results = append(results, benchmark.Result{
					Condition: condition,
					Task:      name,
					Session:   session,
				})
			}
		}
	}

	report := benchmark.Format(benchmark.Summarize(results))
	t.Log("\n" + report)

	err = os.WriteFile(filepath.Join(out, "report.txt"), []byte(report), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}
