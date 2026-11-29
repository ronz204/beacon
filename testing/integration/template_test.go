package integration_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ronz204/beacon/testing/utilities"
)

const claudeTemplate = "../../templates/claude/settings.json"

type templateSettings struct {
	Permissions struct {
		Allow []string `json:"allow"`
		Ask   []string `json:"ask"`
		Deny  []string `json:"deny"`
	} `json:"permissions"`
}

func readTemplate(t *testing.T) (string, templateSettings) {
	t.Helper()

	raw, err := os.ReadFile(claudeTemplate)
	if err != nil {
		t.Fatal(err)
	}

	var parsed templateSettings
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("the template is not valid JSON: %v", err)
	}

	return string(raw), parsed
}

func TestTheClaudeTemplateDeniesPushAndSecrets(t *testing.T) {
	_, template := readTemplate(t)

	for _, want := range []string{
		"Bash(git push *)",
		"PowerShell(git push *)",
		"Read(**/.env)",
	} {
		if !slices.Contains(template.Permissions.Deny, want) {
			t.Errorf("the template does not deny %q", want)
		}
	}
}

func TestInstallKeepsTheClaudeTemplateAndAddsItsOwnRules(t *testing.T) {
	text, template := readTemplate(t)
	root := newBareRepository(t)
	utilities.WriteFile(t, root, ".claude/settings.json", text)

	runInstall(t, root)
	parsed := readSettings(t, root)

	if len(parsed.Permissions.Deny) != len(template.Permissions.Deny) {
		t.Errorf("deny rules changed: %v", parsed.Permissions.Deny)
	}
	for _, want := range []string{"Bash(beacon *)", "PowerShell(beacon *)"} {
		if !slices.Contains(parsed.Permissions.Allow, want) {
			t.Errorf("install did not allow %q", want)
		}
	}

	runInstall(t, root, "--uninstall")

	path := filepath.Join(root, ".claude", "settings.json")
	if utilities.ReadFile(t, path) != text {
		t.Error("uninstall did not give the template back byte for byte")
	}
}
