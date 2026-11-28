package skillset

import "github.com/ronz204/beacon/source/anchor/internal/agents"

const (
	skillFolder = ".agents/skills/"
	skillFile   = "/SKILL.md"
)

type Agent struct {
	Label   string
	Folders []string
}

func Codex() Agent {
	return Agent{Label: "codex", Folders: []string{".codex", ".agents"}}
}

func Gemini() Agent {
	return Agent{Label: "gemini", Folders: []string{".gemini"}}
}

func (a Agent) Name() string { return a.Label }

func (Agent) Moments() []agents.Moment { return nil }

func (a Agent) Markers() []string { return a.Folders }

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
	if piece.Kind != agents.PieceSkill {
		return agents.Placement{}, false
	}

	name := agents.PieceName(piece, spread)

	return agents.Placement{
		Path:    skillFolder + name + skillFile,
		Part:    agents.PartSkill,
		Content: piece.Content,
	}, true
}
