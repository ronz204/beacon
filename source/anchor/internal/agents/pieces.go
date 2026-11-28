package agents

import (
	"strings"

	yaml "go.yaml.in/yaml/v4"

	"github.com/ronz204/beacon/source/anchor/internal/domain/blocks"
)

const PiecePrefix = "beacon-"

type Placement struct {
	Path    string
	Part    Part
	Content string
}

type Placer func(piece Piece) (Placement, bool)

func PieceName(piece Piece) string {
	return PiecePrefix + piece.Name
}

func PieceFiles(pieces []Piece, place Placer) ([]ManagedFile, error) {
	files := make([]ManagedFile, 0, len(pieces))

	for _, piece := range pieces {
		placement, wanted := place(piece)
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

	retired, err := PieceFiles(options.Retired, place)
	if err != nil {
		return Contribution{}, err
	}

	return Contribution{Files: files, Retired: retired}, nil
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
