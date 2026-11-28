package agents

import (
	"slices"
	"strings"

	"github.com/ronz204/beacon/source/anchor/internal/domain/blocks"
	yaml "go.yaml.in/yaml/v4"
)

const PiecePrefix = "beacon-"

type Placement struct {
	Path    string
	Part    Part
	Content string
}

type Placer func(piece Piece, spread bool) (Placement, bool)

func PieceName(piece Piece, spread bool) string {
	name := PiecePrefix + piece.Name
	if spread {
		name += "-" + piece.Variant
	}

	return name
}

func PieceFiles(pieces []Piece, place Placer) ([]ManagedFile, error) {
	files := make([]ManagedFile, 0, len(pieces))
	spread := spreadNames(pieces)

	for _, piece := range pieces {
		placement, wanted := place(piece, spread[piece.Name])
		if !wanted {
			continue
		}

		content, err := blocks.StampManaged(placement.Content)
		if err != nil {
			return nil, err
		}

		files = append(files, ManagedFile{
			Path:    placement.Path,
			Part:    placement.Part,
			Content: content,
		})
	}

	return files, nil
}

func Contribute(options Options, place Placer) (Contribution, error) {
	files, err := PieceFiles(options.Pieces, place)
	if err != nil {
		return Contribution{}, err
	}

	retired, err := Leftovers(options, files, place)

	return Contribution{Files: files, Retired: retired}, err
}

func spreadNames(pieces []Piece) map[string]bool {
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

func Leftovers(
	options Options,
	written []ManagedFile,
	place Placer,
) ([]ManagedFile, error) {
	retired, err := PieceFiles(options.Retired, place)
	if err != nil {
		return nil, err
	}

	for _, piece := range slices.Concat(options.Pieces, options.Retired) {
		if piece.Variant == "" {
			continue
		}

		for _, spread := range []bool{false, true} {
			placement, wanted := place(piece, spread)
			if wanted {
				retired = append(retired, ManagedFile{
					Path: placement.Path,
					Part: placement.Part,
				})
			}
		}
	}

	return slices.DeleteFunc(retired, func(file ManagedFile) bool {
		return slices.ContainsFunc(written, func(other ManagedFile) bool {
			return other.Path == file.Path
		})
	}), nil
}

type Scope struct {
	Paths []string
	Title string
	Body  string
}

func ScopeOf(content string) Scope {
	rest, found := strings.CutPrefix(content, "---\n")
	if !found {
		return Scope{Body: content}
	}

	var head struct {
		Paths []string `yaml:"paths"`
	}

	text, body, closed := strings.Cut(rest, "---\n")
	if !closed {
		return Scope{Body: content}
	}
	_ = yaml.Unmarshal([]byte(text), &head)

	return Scope{
		Paths: head.Paths,
		Title: titleOf(body),
		Body:  strings.TrimLeft(body, "\n"),
	}
}

func titleOf(body string) string {
	for line := range strings.SplitSeq(body, "\n") {
		if title, found := strings.CutPrefix(line, "# "); found {
			return title
		}
	}

	return ""
}

type Detectable interface {
	Markers() []string
}
