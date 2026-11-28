package action

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	defaultCommitMin = 40
	defaultCommitMax = 50
	commitWindow     = 10
)

var (
	subjectShape = regexp.MustCompile(
		`^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)` +
			`(\([a-z0-9._/-]+\))?!?: (.+)$`,
	)
	automatic = []string{
		"Merge ", "Revert \"", "fixup! ", "squash! ", "amend! ",
	}
)

func subjectOf(message string) string {
	for line := range strings.SplitSeq(message, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}

		return line
	}

	return ""
}

func commitProblems(message string, minimum, maximum int) []string {
	subject := subjectOf(message)
	if subject == "" {
		return []string{"the message has no subject"}
	}

	for _, prefix := range automatic {
		if strings.HasPrefix(subject, prefix) {
			return nil
		}
	}

	var problems []string

	match := subjectShape.FindStringSubmatch(subject)
	if match == nil {
		problems = append(problems, "the subject must be type(scope): subject "+
			"with a type of the commit vocabulary")
	}

	size := utf8.RuneCountInString(subject)
	if size < minimum || size > maximum {
		problems = append(problems, fmt.Sprintf(
			"the subject has %d characters, it must have %d to %d",
			size, minimum, maximum,
		))
	}

	if match != nil {
		problems = append(problems, wording(match[3])...)
	}

	return problems
}

func wording(text string) []string {
	var problems []string

	first, _ := utf8.DecodeRuneInString(text)
	if unicode.IsUpper(first) {
		problems = append(problems, "the text after the colon starts in "+
			"lowercase")
	}
	if strings.HasSuffix(text, ".") {
		problems = append(problems, "the subject has no trailing period")
	}

	return problems
}
