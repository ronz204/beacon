package action

import (
	"fmt"
	"path"
	"slices"
)

const (
	columnLimit = 80
	tabWidth    = 4
)

var codeExtensions = map[string][]string{
	"go":     {".go"},
	"bun":    {".ts", ".tsx", ".js"},
	"node":   {".ts", ".tsx", ".js"},
	"python": {".py"},
}

func columns(text string) int {
	width := 0

	for _, char := range text {
		if char == '\t' {
			width += tabWidth
			continue
		}

		width++
	}

	return width
}

func extensionsOf(stacks []string) []string {
	var found []string

	for _, stack := range stacks {
		for _, extension := range codeExtensions[stack] {
			if !slices.Contains(found, extension) {
				found = append(found, extension)
			}
		}
	}

	return found
}

func longLines(lines []AddedLine, stacks []string) []string {
	extensions := extensionsOf(stacks)

	var found []string
	for _, line := range lines {
		if !slices.Contains(extensions, path.Ext(line.Path)) {
			continue
		}

		if width := columns(line.Text); width > columnLimit {
			found = append(found, fmt.Sprintf(
				"%s:%d has %d columns, over %d",
				line.Path, line.Number, width, columnLimit,
			))
		}
	}

	return found
}
