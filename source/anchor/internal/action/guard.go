package action

import (
	"regexp"
	"strings"
)

const guardReason = "this command skips the pre-commit hook that checks " +
	"the promises. Fix what the hook reported, or ask the person to run " +
	"the commit themselves"

const (
	skipsPattern = `\bgit\b[^;&|]*\bcommit\b[^;&|]*` +
		`(--no-verify|\s-[a-z]*n[a-z]*(\s|$))`
	changePattern = `\b(rm|del|erase|remove-item|mv|move|move-item|` +
		`rename-item|cp|copy|copy-item|chmod|sed|set-content|add-content|` +
		`out-file|tee|truncate|ln)\b|>`
)

var (
	quoted        = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	commitSkips   = regexp.MustCompile(skipsPattern)
	hooksPathSet  = regexp.MustCompile(`core\.hookspath`)
	hooksPathRead = regexp.MustCompile(`--get|--show-origin|--list`)
	hooksFolder   = regexp.MustCompile(`\.git[/\\]hooks`)
	hookChange    = regexp.MustCompile(changePattern)
)

func GuardReason(command string) string {
	raw := strings.ToLower(command)
	bare := quoted.ReplaceAllString(raw, `""`)

	switch {
	case commitSkips.MatchString(bare):
		return guardReason
	case hooksPathSet.MatchString(raw) && !hooksPathRead.MatchString(raw):
		return guardReason
	case hooksFolder.MatchString(raw) && hookChange.MatchString(bare):
		return guardReason
	}

	return ""
}
