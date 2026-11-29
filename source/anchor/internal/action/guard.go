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

const nestingLimit = 4

type Verdict struct {
	Decision string
	Reason   string
}

var (
	wipes = map[string]bool{
		"rm": true, "del": true, "erase": true, "remove-item": true,
		"mv": true, "move": true, "move-item": true, "rename-item": true,
		"chmod": true, "truncate": true, "set-content": true,
		"add-content": true, "out-file": true, "tee": true,
	}
	copies = map[string]bool{
		"cp": true, "copy": true, "copy-item": true, "ln": true,
	}
	readFlags = []string{"--get", "--list", "--show-origin", "-l"}
)

func GuardCommand(command string) Verdict {
	return judge(command, 0)
}

func judge(command string, depth int) Verdict {
	for _, tokens := range segmentsOf(command) {
		if verdict := judgeSegment(tokens); verdict.Decision != Allow {
			return verdict
		}
		if depth >= nestingLimit {
			continue
		}

		if verdict := judgeInside(tokens, depth); verdict.Decision != Allow {
			return verdict
		}
	}

	return Verdict{}
}

func judgeInside(tokens segment, depth int) Verdict {
	wrapped := hasInterpreter(tokens)

	for _, token := range tokens {
		spaced := strings.ContainsAny(token, " \t\n")
		nested := hasSubstitution(token) || (wrapped && spaced)
		if !nested {
			continue
		}

		if verdict := judge(token, depth+1); verdict.Decision != Allow {
			return verdict
		}
	}

	return Verdict{}
}

func judgeSegment(tokens segment) Verdict {
	args, isGit := gitArguments(tokens)

	switch {
	case isGit && skipsHook(args):
		return Verdict{Deny, skipReason}
	case redirectsHooks(tokens), setsAliasOrHooksPath(tokens):
		return Verdict{Deny, skipReason}
	case touchesHooks(tokens):
		return Verdict{Deny, hooksReason}
	case unsettlesInstall(tokens):
		return Verdict{Ask, installReason}
	}

	return Verdict{}
}

func setsAliasOrHooksPath(tokens segment) bool {
	if mentions(tokens, "core.hookspath") {
		return !hasAny(tokens, readFlags)
	}

	return mentions(tokens, "alias.") && mentions(tokens, "no-verify")
}

func mentions(tokens segment, needle string) bool {
	for _, token := range tokens {
		if strings.Contains(strings.ToLower(token), needle) {
			return true
		}
	}

	return false
}

func hasAny(tokens segment, flags []string) bool {
	for _, token := range tokens {
		for _, flag := range flags {
			if strings.ToLower(token) == flag {
				return true
			}
		}
	}

	return false
}

func inHooks(token string) bool {
	lower := strings.ToLower(token)

	return strings.Contains(lower, ".git/hooks") ||
		strings.Contains(lower, `.git\hooks`)
}

func redirectsHooks(tokens segment) bool {
	for index, token := range tokens {
		isRedirect := token == ">" && index+1 < len(tokens)
		if isRedirect && inHooks(tokens[index+1]) {
			return true
		}
	}

	return false
}

func touchesHooks(tokens segment) bool {
	for index, token := range tokens {
		verb := baseName(token)
		rest := tokens[index+1:]

		if wipes[verb] && anyInHooks(rest) {
			return true
		}
		if verb == "sed" && sedInPlace(rest) && anyInHooks(rest) {
			return true
		}
		if copies[verb] && len(rest) > 0 && inHooks(rest[len(rest)-1]) {
			return true
		}
	}

	return false
}

func anyInHooks(tokens []string) bool {
	for _, token := range tokens {
		if inHooks(token) {
			return true
		}
	}

	return false
}

func sedInPlace(tokens []string) bool {
	for _, token := range tokens {
		if strings.HasPrefix(token, "-i") || token == "--in-place" {
			return true
		}
	}

	return false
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
