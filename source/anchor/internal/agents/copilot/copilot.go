package copilot

import (
	"strings"

	"github.com/ronz204/beacon/source/anchor/internal/agents"
)

const (
	rulesFolder = ".github/instructions/"
	everything  = "**"
)

type Agent struct{}

func (Agent) Name() string { return "copilot" }

func (Agent) Moments() []agents.Moment { return nil }

func (Agent) Markers() []string {
	return []string{
		".github/copilot-instructions.md",
		".github/instructions",
	}
}

func (Agent) Contribute(
	options agents.Options,
) (agents.Contribution, error) {
	var contribution agents.Contribution
	var err error

	contribution.Files, err = agents.PieceFiles(options.Pieces, place)
	if err != nil {
		return agents.Contribution{}, err
	}

	contribution.Retired, err = agents.Leftovers(
		options,
		contribution.Files,
		place,
	)

	return contribution, err
}

func place(piece agents.Piece, spread bool) (agents.Placement, bool) {
	if piece.Kind != agents.PieceRule {
		return agents.Placement{}, false
	}

	name := agents.PieceName(piece, spread)

	return agents.Placement{
		Path:    rulesFolder + name + ".instructions.md",
		Part:    agents.PartRule,
		Content: frontmatter(agents.ScopeOf(piece.Content)),
	}, true
}

func frontmatter(scope agents.Scope) string {
	applyTo := everything
	if len(scope.Paths) > 0 {
		applyTo = strings.Join(scope.Paths, ",")
	}

	return "---\napplyTo: \"" + applyTo + "\"\n---\n\n" + scope.Body
}
