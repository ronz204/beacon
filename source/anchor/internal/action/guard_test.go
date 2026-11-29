package action_test

import (
	"testing"

	"github.com/ronz204/beacon/source/anchor/internal/action"
)

func TestTheGuardDeniesWhatSkipsOrChangesTheCommitHook(t *testing.T) {
	denied := []string{
		`git commit --no-verify -m "x"`,
		`git commit --no-ver -m "x"`,
		`git commit --no-v`,
		`git commit -n -m "x"`,
		`git commit -nm "x"`,
		`git commit -anm "x"`,
		`git commit -m "x" --amend -n`,
		`git -C repo commit --no-verify`,
		`git --no-pager -c user.name=a commit -n`,
		`/usr/bin/git commit --no-verify`,
		`git.exe commit --no-verify`,
		`GIT_AUTHOR_NAME=a git commit -n`,
		`env GIT_EDITOR=true git commit --no-verify`,
		`git add . && git commit --no-verify -m "x"`,
		`git add . ; git commit -n`,
		`false || git commit -n`,
		`echo ok | git commit -n -F -`,
		`& git commit --no-verify`,
		`bash -c "git commit --no-verify -m 'x'"`,
		`sh -c 'git commit -n'`,
		`powershell -Command "git commit --no-verify"`,
		`pwsh -c "git add .; git commit -n"`,
		`bash -c "bash -c 'git commit -n'"`,
		`eval "git commit --no-verify"`,
		`echo $(git commit -n)`,
		`git commit-tree HEAD^{tree} -m x`,
		`git -c core.hooksPath=/dev/null commit -m "x"`,
		`git -c "core.hooksPath=NUL" commit -m "x"`,
		`git config core.hooksPath /tmp/hooks`,
		`GIT_CONFIG_PARAMETERS="'core.hookspath=x'" git commit`,
		`git config alias.ci "commit --no-verify"`,
		`rm .git/hooks/pre-commit`,
		`Remove-Item ".git\hooks\pre-commit"`,
		`echo exit 0 > .git/hooks/pre-commit`,
		`sed -i 's/beacon/true/' ".git/hooks/pre-commit"`,
		`mv .git/hooks/pre-commit /tmp`,
		"git commit -m x \\\n  --no-verify",
		"git commit -m x `\n  --no-verify",
		`git config --get core.hooksPath && git config core.hooksPath /dev/null`,
		`echo "$(git commit -n -m x)"`,
		`cp /tmp/evil .git/hooks/pre-commit`,
		`sed -i 's/beacon/true/' .git/hooks/pre-commit`,
	}

	for _, command := range denied {
		verdict := action.GuardCommand(command)

		if verdict.Decision != action.Deny || verdict.Reason == "" {
			t.Errorf("not denied: %s (%+v)", command, verdict)
		}
	}
}

func TestTheGuardLetsOrdinaryCommandsPass(t *testing.T) {
	allowed := []string{
		`git commit -m "fix the -n flag of the parser"`,
		`git commit -m "document --no-verify"`,
		`git commit -am "feat(anchor): add the guard"`,
		`git commit -m "x" -F message.txt`,
		`git commit --amend --no-edit`,
		`git commit -m "- fix handling of names"`,
		`git commit -F "- notes"`,
		`git commit --message "- handle nothing" --signoff`,
		`cat .git/hooks/pre-commit > /tmp/x`,
		`cp .git/hooks/pre-commit /tmp/backup`,
		`sed -n p .git/hooks/pre-commit`,
		`git commit --no-gpg-sign -m "x"`,
		`git commit -S -m "x"`,
		`git log --oneline -n 5`,
		`git log -n 3 --format="%h %s"`,
		`git diff --no-index a b`,
		`git config --get core.hooksPath`,
		`git config --list`,
		`git status`,
		`git push origin main`,
		`cat .git/hooks/pre-commit`,
		`ls .git/hooks`,
		`grep -n beacon .git/hooks/pre-commit`,
		`echo "run git commit -n at your own risk"`,
		`bash -c "go test ./..."`,
		`powershell -Command "Get-ChildItem"`,
		`go test ./...`,
		`beacon check`,
		`beacon install --preview`,
	}

	for _, command := range allowed {
		verdict := action.GuardCommand(command)

		if verdict.Decision != action.Allow {
			t.Errorf("not allowed %q: %+v", command, verdict)
		}
	}
}

func TestTheGuardAsksBeforeBeaconIsTakenOffTheProject(t *testing.T) {
	asked := []string{
		`beacon install --uninstall`,
		`beacon install --skip precommit`,
		`bash -c "beacon install --uninstall"`,
	}

	for _, command := range asked {
		verdict := action.GuardCommand(command)

		if verdict.Decision != action.Ask {
			t.Errorf("not asked: %s (%+v)", command, verdict)
		}
	}
}

func TestTheGuardProtectsTheHooksAndTheSettingsFiles(t *testing.T) {
	cases := map[string]string{
		`C:\work\repo\.git\hooks\pre-commit`:       action.Deny,
		`/work/repo/.git/hooks/commit-msg`:         action.Deny,
		`/work/repo/.claude/settings.json`:         action.Ask,
		`C:\work\repo\.claude\settings.local.json`: action.Ask,
		`/work/repo/src/main.go`:                   action.Allow,
		`/work/repo/.claude/rules/beacon.md`:       action.Allow,
	}

	for path, want := range cases {
		if got := action.GuardPath(path).Decision; got != want {
			t.Errorf("%s: decision %q, want %q", path, got, want)
		}
	}
}
