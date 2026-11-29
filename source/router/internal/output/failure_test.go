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
