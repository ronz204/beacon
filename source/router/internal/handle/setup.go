package handle

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/ronz204/beacon/source/router/internal/output"
	"github.com/ronz204/beacon/source/spider"
)

const (
	runnerUnconfiguredCode = "runner_unconfigured"
	runInitHint            = "run beacon init"
	guidePart              = "guide"
)

func missingRunners(
	ctx context.Context,
	project spider.Project,
) []spider.ScanRunner {
	view, err := spider.Init(ctx, project.Worktree(), true, nil)
	if err != nil {
		return nil
	}

	return view.Add
}

func guideMissing(ctx context.Context) bool {
	run, failure := runInstall(ctx, installOptions(true, nil), false, false)
	if failure != nil {
		return false
	}

	for _, change := range run.view.Changes {
		if change.Action == "create" && hasPart(change, guidePart) {
			return true
		}
	}

	return false
}

func setupGaps(ctx context.Context, project spider.Project) []string {
	var gaps []string

	for _, runner := range missingRunners(ctx, project) {
		gaps = append(gaps, fmt.Sprintf(
			"setup: no runner is configured; Beacon proposes %s: %s",
			runner.Name,
			strings.Join(runner.Run, " "),
		))
	}
	if guideMissing(ctx) {
		gaps = append(gaps, "setup: the guide is not installed in the agent")
	}

	return gaps
}

func setupFindings(
	ctx context.Context,
	project spider.Project,
) []spider.Finding {
	var found []spider.Finding

	for _, runner := range missingRunners(ctx, project) {
		found = append(found, spider.Finding{
			Severity: warning,
			Code:     runnerUnconfiguredCode,
			Message:  "no runner is configured; Beacon proposes " + runner.Name,
			File:     catalogFile,
			Cause:    runInitHint,
		})
	}

	return found
}

func withSetup(
	result output.Result,
	data *summaryData,
	gaps []string,
) output.Result {
	if len(gaps) == 0 {
		return result
	}

	data.Setup = gaps
	result.Lines = slices.Concat(
		result.Lines[:1],
		gaps,
		result.Lines[1:],
	)
	if result.Hint == "" {
		result.Hint = runInitHint
	}

	return result
}
