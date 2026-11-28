package handle

import (
	"context"
	"slices"

	"github.com/ronz204/beacon/source/anchor"
	"github.com/ronz204/beacon/source/kernel"
	"github.com/ronz204/beacon/source/spider"
)

const (
	pieceMissing    = "piece_missing"
	pieceOutdated   = "piece_outdated"
	pieceRetired    = "piece_retired"
	pieceEdited     = "piece_edited"
	warning         = "warning"
	runInstallCause = "run beacon install"
)

var catalogParts = []string{"rule", "skill"}

func catalogFindings(
	ctx context.Context,
	project spider.Project,
) []spider.Finding {
	catalog, findings := project.Catalog()
	if len(findings) > 0 || !catalog.Present {
		return nil
	}

	tool, err := anchor.New(ctx, project.Worktree())
	if err != nil {
		return nil
	}

	options := optionsFor(anchor.InstallOptions{Preview: true}, catalog)

	view, err := tool.Install(ctx, options)
	if err != nil {
		return []spider.Finding{unknownPieceFinding(err)}
	}

	var found []spider.Finding
	for _, change := range view.Changes {
		if !isCatalogPart(change.Parts) {
			continue
		}

		found = append(found, spider.Finding{
			Severity: warning,
			Code:     changeCode(change.Action),
			Message:  changeMessage(change.Action),
			File:     change.Path,
			Cause:    runInstallCause,
		})
	}
	for _, kept := range view.Kept {
		if slices.Contains(catalogParts, kept.Part) {
			found = append(found, keptFinding(kept))
		}
	}

	return found
}

func unknownPieceFinding(err error) spider.Finding {
	view := kernel.DescribeFailure(err)

	return spider.Finding{
		Severity: spider.FindingError,
		Code:     view.Code,
		Message:  view.Message,
		File:     catalogFile,
	}
}

func keptFinding(kept anchor.KeptView) spider.Finding {
	return spider.Finding{
		Severity: warning,
		Code:     pieceEdited,
		Message:  "catalog piece was edited by hand; install leaves it as it is",
		File:     kept.Path,
	}
}

func isCatalogPart(parts []string) bool {
	return slices.ContainsFunc(parts, func(part string) bool {
		return slices.Contains(catalogParts, part)
	})
}

func changeCode(action string) string {
	switch action {
	case "create":
		return pieceMissing
	case "delete":
		return pieceRetired
	default:
		return pieceOutdated
	}
}

func changeMessage(action string) string {
	switch action {
	case "create":
		return "catalog piece is not installed"
	case "delete":
		return "installed catalog piece is no longer selected"
	default:
		return "installed catalog piece differs from the current catalog"
	}
}
