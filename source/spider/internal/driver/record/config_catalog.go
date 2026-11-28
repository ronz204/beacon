package record

import (
	"regexp"

	"github.com/ronz204/beacon/source/kernel"
)

var (
	pieceNamePattern = regexp.MustCompile(`^[a-z]{6}$`)
	languagePattern  = regexp.MustCompile(`^[a-z]{2,3}$`)
)

type ConfigLanguage struct {
	Code string
	UI   string
}

type ConfigPaths struct {
	Code      []string
	Tests     []string
	Manifests []string
}

type ConfigCatalog struct {
	Present  bool
	Skip     []string
	Language ConfigLanguage
	Paths    ConfigPaths
}

func configCatalog(f *fields) ConfigCatalog {
	section, found := f.mapping("catalog")
	if !found {
		return ConfigCatalog{}
	}

	catalog := ConfigCatalog{
		Present: true,
		Skip:    many(section, "skip", matching(pieceNamePattern)),
	}

	if language, ok := section.mapping("language"); ok {
		catalog.Language = ConfigLanguage{
			Code: one(language, "code", matching(languagePattern)),
			UI:   one(language, "ui", matching(languagePattern)),
		}
	}
	if paths, ok := section.mapping("paths"); ok {
		catalog.Paths = ConfigPaths{
			Code:      many(paths, "code", globText),
			Tests:     many(paths, "tests", globText),
			Manifests: many(paths, "manifests", globText),
		}
	}

	return catalog
}

func globText(raw string) (string, error) {
	glob, err := kernel.ParsePathGlob(raw)
	if err != nil {
		return "", recordErrors.Fail(
			RecordCatalogInvalid,
			map[string]any{"value": raw},
		)
	}

	return glob.String(), nil
}

func matching(pattern *regexp.Regexp) func(string) (string, error) {
	return func(raw string) (string, error) {
		if !pattern.MatchString(raw) {
			return "", recordErrors.Fail(
				RecordCatalogInvalid,
				map[string]any{"value": raw},
			)
		}

		return raw, nil
	}
}
