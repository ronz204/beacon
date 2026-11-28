package claude

import "github.com/ronz204/beacon/source/anchor/internal/agents"

const (
	rulesFolder = ".claude/rules/"
	skillFolder = ".claude/skills/"
	skillFile   = "/SKILL.md"
)

func place(piece agents.Piece, spread bool) (agents.Placement, bool) {
	name := agents.PieceName(piece, spread)

	if piece.Kind == agents.PieceSkill {
		return agents.Placement{
			Path:    skillFolder + name + skillFile,
			Part:    agents.PartSkill,
			Content: piece.Content,
		}, true
	}

	return agents.Placement{
		Path:    rulesFolder + name + ".md",
		Part:    agents.PartRule,
		Content: piece.Content,
	}, true
}
