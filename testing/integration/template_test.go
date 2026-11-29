package integration_test

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

type policySettings struct {
	Permissions struct {
		Allow []string `json:"allow"`
		Ask   []string `json:"ask"`
		Deny  []string `json:"deny"`
	} `json:"permissions"`
}

func readPolicy(t *testing.T, root string) policySettings {
	t.Helper()

	settings := filepath.Join(root, ".claude", "settings.json")
	var parsed policySettings
	text := utilities.ReadFile(t, settings)
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		t.Fatalf("invalid settings %q: %v", text, err)
	}

	return parsed
}

func TestInstallAddsTheDefaultPermissionPolicy(t *testing.T) {
	root := newBareRepository(t)

	runInstall(t, root)
	parsed := readPolicy(t, root)

	for _, want := range []string{
		"Bash(git push *)",
		"PowerShell(git push *)",
		"Read(**/.env)",
	} {
		if !slices.Contains(parsed.Permissions.Deny, want) {
			t.Errorf("install did not deny %q", want)
		}
	}
	if !slices.Contains(parsed.Permissions.Ask, "Bash(git commit *)") {
		t.Errorf("ask = %v", parsed.Permissions.Ask)
	}
}

func TestInstallCanLeaveThePolicyOut(t *testing.T) {
	root := newBareRepository(t)

	data := runInstall(t, root, "--skip", "permissions")
	parsed := readPolicy(t, root)

	if len(parsed.Permissions.Deny) != 0 || len(parsed.Permissions.Ask) != 0 {
		t.Errorf("permissions = %+v", parsed.Permissions)
	}
	if !slices.Contains(data.Skipped, "permissions") {
		t.Errorf("skipped = %v", data.Skipped)
	}
}

func TestInstallDoesNotRepeatARuleThePersonAlreadyHad(t *testing.T) {
	root := newBareRepository(t)
	utilities.WriteFile(t, root, ".claude/settings.json", existingSettings)

	runInstall(t, root)
	parsed := readPolicy(t, root)

	count := 0
	for _, rule := range parsed.Permissions.Deny {
		if rule == "Read(**/.env)" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("Read(**/.env) appears %d times", count)
	}
}

func TestUninstallKeepsThePermissionPolicy(t *testing.T) {
	root := newBareRepository(t)

	runInstall(t, root)
	runInstall(t, root, "--uninstall")
	parsed := readPolicy(t, root)

	if !slices.Contains(parsed.Permissions.Deny, "Bash(git push *)") {
		t.Errorf("uninstall removed the policy: %v", parsed.Permissions.Deny)
	}
	for _, rule := range parsed.Permissions.Allow {
		if rule == "Bash(beacon *)" {
			t.Error("uninstall kept the beacon allow rule")
		}
	}
}
