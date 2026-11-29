package router_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ronz204/beacon/source/router"
)

func TestTheVersionFlagPrintsTheStampedVersion(t *testing.T) {
	previous := router.Version
	router.Version = "1.2.3"
	t.Cleanup(func() { router.Version = previous })

	var stdout bytes.Buffer
	code := router.Run(
		[]string{"--version"},
		strings.NewReader(""),
		&stdout,
		&bytes.Buffer{},
	)

	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(stdout.String(), "1.2.3") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestTheVersionFallsBackToDevWhenNothingIsStamped(t *testing.T) {
	previous := router.Version
	router.Version = ""
	t.Cleanup(func() { router.Version = previous })

	var stdout bytes.Buffer
	router.Run(
		[]string{"--version"},
		strings.NewReader(""),
		&stdout,
		&bytes.Buffer{},
	)

	if !strings.Contains(stdout.String(), "dev") {
		t.Errorf("stdout = %q", stdout.String())
	}
}
