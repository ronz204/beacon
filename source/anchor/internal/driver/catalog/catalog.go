package catalog

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
	"text/template"

	"github.com/ronz204/beacon/source/anchor/internal/action"
	"github.com/ronz204/beacon/source/anchor/internal/agents"
)

const (
	rulesFolder    = "rules"
	skillsFolder   = "skills"
	skillFile      = "SKILL.md"
	templateSuffix = ".tmpl"
	ruleSuffix     = ".md"
	stub           = "---\n---\n"
)

type Language struct {
	Code string
	UI   string
}

type Binding struct {
	Language  Language
	Code      []string
	Tests     []string
	Manifests []string
}

func DefaultBinding() Binding {
	return Binding{Language: Language{Code: "en"}}
}

type Catalog struct {
	source fs.FS
}

func New(source fs.FS) Catalog {
	return Catalog{source: source}
}

func (c Catalog) Everything(binding Binding) ([]agents.Piece, error) {
	rules, err := c.rules(binding)
	if err != nil {
		return nil, err
	}

	skills, err := c.skills(binding)
	if err != nil {
		return nil, err
	}

	return append(rules, skills...), nil
}

func (c Catalog) Select(
	skip []string,
	binding Binding,
) ([]agents.Piece, error) {
	every, err := c.Everything(binding)
	if err != nil {
		return nil, err
	}

	for _, name := range skip {
		if !hasPiece(every, name) {
			return nil, action.FailName(action.PieceUnknown, name)
		}
	}

	return slices.DeleteFunc(every, func(piece agents.Piece) bool {
		return slices.Contains(skip, piece.Name)
	}), nil
}

var supersededNames = []string{"finish", "divide", "digest"}

func (Catalog) Superseded() []agents.Piece {
	pieces := make([]agents.Piece, 0, len(supersededNames))

	for _, name := range supersededNames {
		pieces = append(pieces, agents.Piece{
			Kind:    agents.PieceSkill,
			Name:    name,
			Content: stub,
		})
	}

	return pieces
}

func hasPiece(pieces []agents.Piece, name string) bool {
	return slices.ContainsFunc(pieces, func(piece agents.Piece) bool {
		return piece.Name == name
	})
}

func (c Catalog) rules(binding Binding) ([]agents.Piece, error) {
	entries, err := readFolder(c.source, rulesFolder)
	if err != nil {
		return nil, err
	}

	var pieces []agents.Piece
	for _, entry := range entries {
		file := strings.TrimSuffix(entry.Name(), templateSuffix)
		name, isRule := strings.CutSuffix(file, ruleSuffix)
		if entry.IsDir() || !isRule {
			continue
		}

		content, err := c.render(
			path.Join(rulesFolder, entry.Name()),
			binding,
		)
		if err != nil {
			return nil, err
		}

		pieces = append(pieces, agents.Piece{
			Kind:    agents.PieceRule,
			Name:    name,
			Content: content,
		})
	}

	return pieces, nil
}

func (c Catalog) skills(binding Binding) ([]agents.Piece, error) {
	entries, err := readFolder(c.source, skillsFolder)
	if err != nil {
		return nil, err
	}

	var pieces []agents.Piece
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		content, err := c.renderSkill(
			path.Join(skillsFolder, entry.Name()),
			binding,
		)
		if err != nil {
			return nil, err
		}

		pieces = append(pieces, agents.Piece{
			Kind:    agents.PieceSkill,
			Name:    entry.Name(),
			Content: content,
		})
	}

	return pieces, nil
}

func (c Catalog) renderSkill(
	folder string,
	binding Binding,
) (string, error) {
	target := path.Join(folder, skillFile)

	if _, err := fs.Stat(c.source, target+templateSuffix); err == nil {
		return c.render(target+templateSuffix, binding)
	}

	return c.render(target, binding)
}

func (c Catalog) render(target string, binding Binding) (string, error) {
	data, err := fs.ReadFile(c.source, target)
	if err != nil {
		return "", assetFailure(target, err)
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasSuffix(target, templateSuffix) {
		return text, nil
	}

	parsed, err := template.New(target).
		Option("missingkey=error").
		Parse(text)
	if err != nil {
		return "", assetFailure(target, err)
	}

	var rendered bytes.Buffer
	if err := parsed.Execute(&rendered, binding); err != nil {
		return "", assetFailure(target, err)
	}

	return rendered.String(), nil
}

func readFolder(source fs.FS, folder string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(source, folder)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, assetFailure(folder, err)
	}

	return entries, nil
}

func assetFailure(target string, cause error) error {
	return action.FailInstall(action.AssetInvalid, target, cause)
}
