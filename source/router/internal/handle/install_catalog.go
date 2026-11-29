package handle

import (
	"context"
	"os"
	"slices"

	"github.com/ronz204/beacon/source/anchor"
	"github.com/ronz204/beacon/source/router/internal/output"
	"github.com/ronz204/beacon/source/spider"
	"github.com/ronz204/beacon/source/weaver"
)

const (
	defaultLanguage = "en"
	catalogFile     = ".beacon/config.yaml"
)

type installResult struct {
	anchor.InstallView
	Catalog  *spider.CatalogConfig `json:"catalog,omitempty"`
	Recorded bool                  `json:"recorded"`
}

type catalogOutcome struct {
	config   spider.CatalogConfig
	changed  bool
	recorded bool
}

func foundProject() (spider.Project, bool) {
	directory, err := os.Getwd()
	if err != nil {
		return spider.Project{}, false
	}

	project, err := spider.Locate(directory)

	return project, err == nil
}

func resolveCatalog(
	ctx context.Context,
	project spider.Project,
	tool anchor.Anchor,
	options anchor.InstallOptions,
	approve bool,
) (anchor.InstallOptions, catalogOutcome, *output.Failure) {
	current, findings := project.Catalog()
	if failure := stateFailure(findings); failure != nil {
		return options, catalogOutcome{}, failure
	}

	desired := desiredCatalog(current, options)
	resolved := optionsFor(options, desired)

	if err := tool.Validate(resolved); err != nil {
		return options, catalogOutcome{}, errorFailure(err)
	}

	if !project.HasConfig() {
		return resolved, catalogOutcome{config: desired}, nil
	}

	outcome := catalogOutcome{
		config:  desired,
		changed: !sameCatalog(current, desired),
	}
	if !outcome.changed || options.Preview {
		return resolved, outcome, nil
	}

	failure := recordCatalog(ctx, project, desired, approve)
	outcome.recorded = failure == nil

	return resolved, outcome, failure
}

func recordCatalog(
	ctx context.Context,
	project spider.Project,
	desired spider.CatalogConfig,
	approve bool,
) *output.Failure {
	payload, err := project.CatalogPayload(desired)
	if err != nil {
		return errorFailure(err)
	}

	tool := weaver.New(project)
	yes := approve || tool.PersonPresent(ctx)

	view, err := tool.Record(ctx, payload, yes)
	if err != nil {
		failure := errorFailure(err)
		failure.Lines = changeLines(view.Changes)

		return failure
	}

	return nil
}

func desiredCatalog(
	current spider.CatalogConfig,
	options anchor.InstallOptions,
) spider.CatalogConfig {
	desired := current
	desired.Present = true
	desired.Skip = union(current.Skip, options.SkipPieces)

	if desired.Language.Code == "" {
		desired.Language.Code = defaultLanguage
	}

	return desired
}

func union(base, extra []string) []string {
	merged := slices.Clone(base)

	for _, name := range extra {
		if !slices.Contains(merged, name) {
			merged = append(merged, name)
		}
	}

	return merged
}

func sameCatalog(a, b spider.CatalogConfig) bool {
	if a.Present != b.Present || a.Language != b.Language {
		return false
	}
	if !slices.Equal(a.Skip, b.Skip) {
		return false
	}

	return samePaths(a.Paths, b.Paths)
}

func samePaths(a, b spider.CatalogPaths) bool {
	if !slices.Equal(a.Code, b.Code) {
		return false
	}

	return slices.Equal(a.Tests, b.Tests) &&
		slices.Equal(a.Manifests, b.Manifests)
}

func optionsFor(
	options anchor.InstallOptions,
	catalog spider.CatalogConfig,
) anchor.InstallOptions {
	options.SkipPieces = catalog.Skip
	options.Reconcile = true
	options.Binding = anchor.CatalogBinding{
		Language:  catalog.Language.Code,
		UI:        catalog.Language.UI,
		Code:      catalog.Paths.Code,
		Tests:     catalog.Paths.Tests,
		Manifests: catalog.Paths.Manifests,
	}

	return options
}

func catalogLines(preview bool, outcome catalogOutcome) []string {
	switch {
	case outcome.recorded:
		return []string{"recorded catalog in " + catalogFile}
	case preview && outcome.changed:
		return []string{"would record catalog in " + catalogFile}
	}

	return nil
}
