package action

import "strings"

const (
	Allow = ""
	Deny  = "deny"
	Ask   = "ask"
)

const (
	skipReason = "this command skips the pre-commit hook that checks the " +
		"promises. Fix what the hook reported, or ask the person to run " +
		"the commit themselves"
	hooksReason = "the pre-commit hook is how Beacon checks the promises " +
		"before a commit, so it is not for an agent to change. Ask the " +
		"person to change it"
	settingsReason = "this file registers the Beacon hooks of the project. " +
		"Ask the person before changing it"
	installReason = "this removes or leaves out what Beacon installed. Ask " +
		"the person before running it"
)

type Verdict struct {
	Decision string
	Reason   string
}

var mutations = map[string]bool{
	"rm": true, "del": true, "erase": true, "remove-item": true,
	"mv": true, "move": true, "move-item": true, "rename-item": true,
	"cp": true, "copy": true, "copy-item": true, "chmod": true,
	"sed": true, "set-content": true, "add-content": true,
	"out-file": true, "tee": true, "truncate": true, "ln": true, ">": true,
}

func GuardCommand(command string) Verdict {
	lower := strings.ToLower(command)

	if strings.Contains(lower, "core.hookspath") &&
		!strings.Contains(lower, "--get") &&
		!strings.Contains(lower, "--list") {
		return Verdict{Deny, skipReason}
	}
	if strings.Contains(lower, "alias.") &&
		strings.Contains(lower, "no-verify") {
		return Verdict{Deny, skipReason}
	}

	return judge(command, 0)
}

const nestingLimit = 4

func judge(command string, depth int) Verdict {
	for _, tokens := range segmentsOf(command) {
		if verdict := judgeSegment(tokens); verdict.Decision != Allow {
			return verdict
		}
		if depth >= nestingLimit || !hasInterpreter(tokens) {
			continue
		}

		for _, token := range tokens {
			if !strings.ContainsAny(token, " \t") {
				continue
			}
			if verdict := judge(token, depth+1); verdict.Decision != Allow {
				return verdict
			}
		}
	}

	return Verdict{}
}

func judgeSegment(tokens segment) Verdict {
	if args, found := gitArguments(tokens); found && skipsHook(args) {
		return Verdict{Deny, skipReason}
	}
	if touchesHooks(tokens) {
		return Verdict{Deny, hooksReason}
	}
	if unsettlesInstall(tokens) {
		return Verdict{Ask, installReason}
	}

	return Verdict{}
}

func touchesHooks(tokens segment) bool {
	inHooks, mutates := false, false

	for _, token := range tokens {
		lower := strings.ToLower(token)
		if strings.Contains(lower, ".git/hooks") ||
			strings.Contains(lower, `.git\hooks`) {
			inHooks = true
		}

		mutates = mutates || mutations[baseName(lower)]
	}

	return inHooks && mutates
}

func unsettlesInstall(tokens segment) bool {
	installing, leaving := false, false

	for index, token := range tokens {
		if baseName(token) == "beacon" && index+1 < len(tokens) {
			installing = tokens[index+1] == "install"
		}
		if token == "--uninstall" || token == "--skip" {
			leaving = true
		}
	}

	return installing && leaving
}

func GuardPath(path string) Verdict {
	slashed := strings.ToLower(strings.ReplaceAll(path, `\`, "/"))

	switch {
	case strings.Contains(slashed, ".git/hooks/"):
		return Verdict{Deny, hooksReason}
	case strings.HasSuffix(slashed, ".claude/settings.json"),
		strings.HasSuffix(slashed, ".claude/settings.local.json"):
		return Verdict{Ask, settingsReason}
	}

	return Verdict{}
}
