package action

import (
	"fmt"
	"regexp"
	"slices"
)

const branchLimit = 50

var (
	branchShape = regexp.MustCompile(
		`^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)/` +
			`[a-z0-9]+(-[a-z0-9]+){1,4}$`,
	)
	defaultBranches = []string{"main", "master", "develop", "trunk", "HEAD", ""}
)

func branchProblems(name string) []string {
	if slices.Contains(defaultBranches, name) {
		return nil
	}

	var problems []string

	if !branchShape.MatchString(name) {
		problems = append(problems, "the branch must be <type>/<slug> with "+
			"two to five lowercase words joined by hyphens")
	}
	if len(name) >= branchLimit {
		problems = append(problems, fmt.Sprintf(
			"the branch name has %d characters, under %d are allowed",
			len(name), branchLimit,
		))
	}

	return problems
}
