package action_test

import (
	"testing"

	"github.com/ronz204/beacon/source/anchor/internal/action"
)

func TestTheGuardDeniesWhatSkipsOrChangesTheCommitHook(t *testing.T) {
	denied := []string{
		`git commit --no-verify -m "x"`,
		`git commit -n -m "x"`,
		`git commit -nm "x"`,
		`git commit -m "x" --amend -n`,
		`git -C repo commit --no-verify`,
		`git add . && git commit --no-verify -m "x"`,
		`git -c core.hooksPath=/dev/null commit -m "x"`,
		`git -c "core.hooksPath=NUL" commit -m "x"`,
		`git config core.hooksPath /tmp/hooks`,
		`rm .git/hooks/pre-commit`,
		`Remove-Item ".git\hooks\pre-commit"`,
		`echo exit 0 > .git/hooks/pre-commit`,
		`sed -i 's/beacon/true/' ".git/hooks/pre-commit"`,
	}

	for _, command := range denied {
		if action.GuardReason(command) == "" {
			t.Errorf("not denied: %s", command)
		}
	}
}

func TestTheGuardLetsOrdinaryCommandsPass(t *testing.T) {
	allowed := []string{
		`git commit -m "fix the -n flag of the parser"`,
		`git commit -m "document --no-verify"`,
		`git commit -am "feat(anchor): add the guard"`,
		`git commit --amend --no-edit`,
		`git log --oneline -n 5`,
		`git config --get core.hooksPath`,
		`git status`,
		`cat .git/hooks/pre-commit`,
		`ls .git/hooks`,
		`go test ./...`,
		`beacon check`,
	}

	for _, command := range allowed {
		if reason := action.GuardReason(command); reason != "" {
			t.Errorf("denied %q: %s", command, reason)
		}
	}
}
