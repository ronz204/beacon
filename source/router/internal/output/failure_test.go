package output_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ronz204/beacon/source/router/internal/output"
)

func TestAFailureWithoutLinesPrintsItsDetails(t *testing.T) {
	var stderr bytes.Buffer
	printer := output.Printer{Stdout: &bytes.Buffer{}, Stderr: &stderr}

	printer.Report(output.Result{}, &output.Failure{
		Code:    "payload_invalid",
		Message: "the payload does not describe a valid record",
		Hint:    "fix the fields listed in details and rerun",
		Details: map[string]any{"field": "status"},
	})

	if !strings.Contains(stderr.String(), `details: {"field":"status"}`) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestAFailureWithLinesDoesNotRepeatItsDetails(t *testing.T) {
	var stderr bytes.Buffer
	printer := output.Printer{Stdout: &bytes.Buffer{}, Stderr: &stderr}

	printer.Report(output.Result{}, &output.Failure{
		Code:    "state_invalid",
		Message: "the project state has problems",
		Hint:    "fix the reported records",
		Details: map[string]any{"field": "status"},
		Lines:   []string{"a.yaml"},
	})

	if strings.Contains(stderr.String(), "details:") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestAFailureWithEmptyDetailsPrintsNoDetails(t *testing.T) {
	var nothing map[string]string

	for _, details := range []any{nothing, map[string]any{}, []string{}} {
		var stderr bytes.Buffer
		printer := output.Printer{Stdout: &bytes.Buffer{}, Stderr: &stderr}

		printer.Report(output.Result{}, &output.Failure{
			Code:    "record_missing",
			Message: "no record has that id",
			Hint:    "run beacon find <text> to get the id",
			Details: details,
		})

		if strings.Contains(stderr.String(), "details:") {
			t.Errorf("stderr = %q", stderr.String())
		}
	}
}

func TestAFailureReadsWhatHappenedThenWhatToDo(t *testing.T) {
	var stderr bytes.Buffer
	printer := output.Printer{Stdout: &bytes.Buffer{}, Stderr: &stderr}

	printer.Report(output.Result{}, &output.Failure{
		Code:    "state_invalid",
		Message: "the project state has problems",
		Hint:    "fix the reported records",
		Lines:   []string{"a.yaml"},
	})

	want := "state_invalid: the project state has problems\n" +
		"a.yaml\n" +
		"next: fix the reported records\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestAFailureWithoutAHintPrintsNoNextLine(t *testing.T) {
	var stderr bytes.Buffer
	printer := output.Printer{Stdout: &bytes.Buffer{}, Stderr: &stderr}

	printer.Report(output.Result{}, &output.Failure{
		Code:    "state_invalid",
		Message: "the project state has problems",
	})

	if strings.Contains(stderr.String(), "next:") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestAResultEndsWithItsNextStep(t *testing.T) {
	var stdout bytes.Buffer
	printer := output.Printer{Stdout: &stdout, Stderr: &bytes.Buffer{}}

	printer.Report(output.Result{
		Lines: []string{"init: set up this repository"},
		Hint:  "run beacon brief",
	}, nil)

	want := "init: set up this repository\nnext: run beacon brief\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}
