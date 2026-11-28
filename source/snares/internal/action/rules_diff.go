package action

import (
	"strconv"
	"strings"
)

const (
	fileMarker = "+++ b/"
	hunkMarker = "@@ "
)

func ParseAdded(diff string) []AddedLine {
	var lines []AddedLine
	var file string
	number := 0

	for line := range strings.SplitSeq(diff, "\n") {
		line = strings.TrimRight(line, "\r")

		switch {
		case strings.HasPrefix(line, fileMarker):
			file = strings.TrimPrefix(line, fileMarker)
		case strings.HasPrefix(line, "+++ "):
			file = ""
		case strings.HasPrefix(line, hunkMarker):
			number = hunkStart(line)
		case strings.HasPrefix(line, "+") && file != "":
			lines = append(lines, AddedLine{
				Path:   file,
				Number: number,
				Text:   strings.TrimPrefix(line, "+"),
			})
			number++
		}
	}

	return lines
}

func hunkStart(header string) int {
	_, rest, found := strings.Cut(header, "+")
	if !found {
		return 0
	}

	field, _, _ := strings.Cut(rest, " ")
	start, _, _ := strings.Cut(field, ",")

	number, err := strconv.Atoi(start)
	if err != nil {
		return 0
	}

	return number
}
