package cursor

import (
	"strings"

	"github.com/ronz204/beacon/source/anchor/internal/agents"
)

const rulesFolder = ".cursor/rules/"

type Agent struct{}

func (Agent) Name() string {
	return "cursor"
}

func (Agent) Moments() []agents.Moment {
	return nil
}

func (Agent) Markers() []string {
	return []string{".cursor"}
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

	return agents.Placement{
		Path:    rulesFolder + agents.PieceName(piece, spread) + ".mdc",
		Part:    agents.PartRule,
		Content: frontmatter(agents.ScopeOf(piece.Content)),
	}, true
}

func frontmatter(scope agents.Scope) string {
	var head strings.Builder

	head.WriteString("---\n")
	head.WriteString("description: " + scope.Title + "\n")

	if len(scope.Paths) == 0 {
		head.WriteString("alwaysApply: true\n")
	} else {
		head.WriteString("globs: " + strings.Join(scope.Paths, ",") + "\n")
		head.WriteString("alwaysApply: false\n")
	}

	head.WriteString("---\n\n")

	return head.String() + scope.Body
}
