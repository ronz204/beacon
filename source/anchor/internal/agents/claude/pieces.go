package claude

import (
	"slices"

	"github.com/ronz204/beacon/source/anchor/internal/agents"
	"github.com/ronz204/beacon/source/anchor/internal/domain/blocks"
)

const (
	piecePrefix = "beacon-"
	rulesFolder = ".claude/rules/"
	skillFolder = ".claude/skills/"
	skillFile   = "/SKILL.md"
)

func pieceFiles(pieces []agents.Piece) ([]agents.ManagedFile, error) {
	files := make([]agents.ManagedFile, 0, len(pieces))
	spread := spreadNames(pieces)

	for _, piece := range pieces {
		content, err := blocks.StampManaged(piece.Content)
		if err != nil {
			return nil, err
		}

		path, part := pieceTarget(piece, spread[piece.Name])
		files = append(files, agents.ManagedFile{
			Path:    path,
			Part:    part,
			Content: content,
		})
	}

	return files, nil
}

func spreadNames(pieces []agents.Piece) map[string]bool {
	seen := map[string]string{}
	spread := map[string]bool{}

	for _, piece := range pieces {
		first, found := seen[piece.Name]
		if found && first != piece.Variant {
			spread[piece.Name] = true
		}

		seen[piece.Name] = piece.Variant
	}

	return spread
}

func leftovers(
	options agents.Options,
	written []agents.ManagedFile,
) ([]agents.ManagedFile, error) {
	retired, err := pieceFiles(options.Retired)
	if err != nil {
		return nil, err
	}

	for _, piece := range slices.Concat(options.Pieces, options.Retired) {
		if piece.Variant == "" {
			continue
		}

		for _, spread := range []bool{false, true} {
			path, part := pieceTarget(piece, spread)
			retired = append(
				retired,
				agents.ManagedFile{Path: path, Part: part},
			)
		}
	}

	return slices.DeleteFunc(retired, func(file agents.ManagedFile) bool {
		return slices.ContainsFunc(written, func(w agents.ManagedFile) bool {
			return w.Path == file.Path
		})
	}), nil
}

func pieceTarget(piece agents.Piece, spread bool) (string, agents.Part) {
	name := piecePrefix + piece.Name
	if spread {
		name += "-" + piece.Variant
	}

	if piece.Kind == agents.PieceSkill {
		return skillFolder + name + skillFile, agents.PartSkill
	}

	return rulesFolder + name + ".md", agents.PartRule
}
