package action

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

var (
	importLine = regexp.MustCompile(
		`^\s*(?:import\s+)?(?:[A-Za-z_.]+\s+)?"([^"]+)"\s*$`,
	)
	storageTag = regexp.MustCompile("`[^`]*(json|yaml):\"")
	impure     = []string{
		"os", "io/fs", "net", "os/exec", "log", "math/rand", "crypto/rand",
	}
)

const domainFolder = "internal/domain/"

func inDomain(file string) bool {
	if path.Ext(file) != ".go" || strings.HasSuffix(file, "_test.go") {
		return false
	}

	return strings.HasPrefix(file, domainFolder) ||
		strings.Contains(file, "/"+domainFolder)
}

func forbiddenImport(name string) bool {
	first, _, _ := strings.Cut(name, "/")
	if strings.Contains(first, ".") {
		return !strings.HasSuffix(name, "/kernel") &&
			!strings.Contains(name, "/kernel/")
	}

	for _, banned := range impure {
		if name == banned || strings.HasPrefix(name, banned+"/") {
			return true
		}
	}

	return false
}

func domainProblems(lines []AddedLine) []string {
	var found []string

	for _, line := range lines {
		if !inDomain(line.Path) {
			continue
		}

		where := fmt.Sprintf("%s:%d", line.Path, line.Number)

		if match := importLine.FindStringSubmatch(line.Text); match != nil &&
			forbiddenImport(match[1]) {
			found = append(found, where+" imports "+match[1])
		}
		if storageTag.MatchString(line.Text) {
			found = append(found, where+" has a storage tag")
		}
		if strings.Contains(line.Text, "time.Now(") {
			found = append(found, where+" reads the clock")
		}
	}

	return found
}
