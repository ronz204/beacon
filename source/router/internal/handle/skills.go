package handle

import (
	"slices"

	"github.com/ronz204/beacon/source/anchor"
	"github.com/ronz204/beacon/source/spider"
)

type skillPointer struct {
	skill  string
	covers string
	person bool
}

var pointers = map[string]skillPointer{
	"blocked": {
		skill:  "elicit",
		covers: "an open question that blocks work",
	},
	"no_goal": {
		skill:  "elicit",
		covers: "a product that is not shaped yet",
	},
	"unshaped": {
		skill:  "elicit",
		covers: "a product that is not shaped yet",
	},
	"red": {
		skill:  "locate",
		covers: "a red promise",
	},
	"stale": {
		skill:  "refute",
		covers: "a stale decision",
		person: true,
	},
}

func skillPointers(root string, signals []spider.Signal) []string {
	installed := anchor.InstalledSkills(root)

	var lines []string
	for _, signal := range signals {
		pointer, found := pointers[signal.Kind]
		if !found || !slices.Contains(installed, pointer.skill) {
			continue
		}

		line := pointer.line()
		if !slices.Contains(lines, line) {
			lines = append(lines, line)
		}
	}

	return lines
}

func (p skillPointer) line() string {
	if p.person {
		return "the person can run /beacon-" + p.skill + " for " + p.covers
	}

	return "beacon-" + p.skill + " covers " + p.covers
}

func skillLines(project spider.Project, signals []spider.Signal) []string {
	pointed := skillPointers(project.Worktree(), signals)

	lines := make([]string, 0, len(pointed))
	for _, line := range pointed {
		lines = append(lines, "skill: "+line)
	}

	return lines
}
