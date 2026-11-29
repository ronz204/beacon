package handle

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/ronz204/beacon/source/anchor"
	"github.com/ronz204/beacon/source/router/internal/output"
	"github.com/spf13/cobra"
)

const (
	skipHooks     = "hooks"
	skipReinject  = "reinject"
	skipPrecommit = "precommit"
	skipPolicy    = "permissions"
)

var skipParts = []string{
	skipHooks,
	skipReinject,
	skipPrecommit,
	skipPolicy,
}

func Install(printer *output.Printer) *cobra.Command {
	var preview, uninstall, approve bool
	var skip []string

	command := &cobra.Command{
		Use:   "install",
		Short: "Install Beacon in the coding agents of this repository",
		Args:  cobra.NoArgs,
		RunE: execute(printer, func(
			command *cobra.Command,
			_ []string,
		) (output.Result, *output.Failure) {
			run, failure := runInstall(
				command.Context(),
				installOptions(preview, skip),
				uninstall,
				approve,
			)
			if failure != nil {
				return output.Result{}, failure
			}

			return output.Result{
				Data:  run.result(),
				Hint:  installHint(run.view),
				Lines: installLines(run.view, run.outcome),
			}, nil
		}),
	}

	flags := command.Flags()
	flags.BoolVar(&preview, "preview", false, "show the changes without writing")
	flags.BoolVar(&uninstall, "uninstall", false, "remove what install added")
	flags.StringSliceVar(
		&skip,
		"skip",
		nil,
		"leave out hooks, reinject, precommit, permissions or a piece by name",
	)
	flags.BoolVar(
		&approve,
		"approve",
		false,
		"pass the person's yes to a change of the catalog",
	)

	return command
}

type installRun struct {
	view    anchor.InstallView
	outcome catalogOutcome
	saving  bool
}

func (r installRun) result() installResult {
	result := installResult{
		InstallView: r.view,
		Recorded:    r.outcome.recorded,
	}
	if r.saving {
		result.Catalog = &r.outcome.config
	}

	return result
}

func runInstall(
	ctx context.Context,
	options anchor.InstallOptions,
	uninstall bool,
	approve bool,
) (installRun, *output.Failure) {
	directory, err := os.Getwd()
	if err != nil {
		return installRun{}, projectFailure(err)
	}

	tool, err := anchor.New(ctx, directory)
	if err != nil {
		return installRun{}, errorFailure(err)
	}

	project, inProject := foundProject()
	run := installRun{saving: inProject && !uninstall}

	if run.saving {
		var failure *output.Failure

		options, run.outcome, failure = resolveCatalog(
			ctx,
			project,
			tool,
			options,
			approve,
		)
		if failure != nil {
			return installRun{}, failure
		}
	}

	apply := tool.Install
	if uninstall {
		apply = tool.Uninstall
	}

	run.view, err = apply(ctx, options)
	if err != nil {
		return installRun{}, errorFailure(err)
	}

	return run, nil
}

func installOptions(
	preview bool,
	skip []string,
) anchor.InstallOptions {
	hooks := !slices.Contains(skip, skipHooks)

	return anchor.InstallOptions{
		Preview:    preview,
		Hooks:      hooks,
		Reinject:   hooks && !slices.Contains(skip, skipReinject),
		Precommit:  !slices.Contains(skip, skipPrecommit),
		Policy:     !slices.Contains(skip, skipPolicy),
		SkipPieces: pieceNames(skip),
	}
}

func pieceNames(skip []string) []string {
	return slices.DeleteFunc(slices.Clone(skip), func(name string) bool {
		return slices.Contains(skipParts, name)
	})
}

func installHint(view anchor.InstallView) string {
	if view.Initialized || view.Uninstall {
		return ""
	}

	return createProjectHint
}

func installLines(
	view anchor.InstallView,
	outcome catalogOutcome,
) []string {
	var lines []string

	if view.Preview {
		lines = append(lines, "preview: nothing was written")
	}

	for _, change := range view.Changes {
		lines = append(lines, changeLine(view.Preview, change))

		if view.Preview {
			lines = append(lines, addedLines(change)...)
		}
	}
	if len(view.Changes) == 0 {
		lines = append(lines, "nothing to change")
	}

	lines = append(lines, catalogLines(view.Preview, outcome)...)

	for _, kept := range view.Kept {
		lines = append(lines, fmt.Sprintf(
			"kept %s (%s): edited by hand, left as it is",
			kept.Path,
			kept.Part,
		))
	}
	if len(view.Skipped) > 0 {
		lines = append(lines, "skipped: "+strings.Join(view.Skipped, ", "))
	}
	for _, note := range view.Review {
		lines = append(lines, "review: "+note)
	}

	return lines
}

func changeLine(preview bool, change anchor.ChangeView) string {
	verb := change.Action
	if preview {
		verb = "would " + verb
	}

	return fmt.Sprintf(
		"%s %s (%s)",
		verb,
		change.Path,
		strings.Join(change.Parts, ", "),
	)
}

func addedLines(change anchor.ChangeView) []string {
	if change.Action == "delete" {
		return nil
	}

	known := map[string]bool{}
	for line := range strings.SplitSeq(change.Before, "\n") {
		known[line] = true
	}

	var added []string
	for line := range strings.SplitSeq(change.After, "\n") {
		if !known[line] && line != "" {
			added = append(added, "  + "+strings.TrimSuffix(line, "\r"))
		}
	}

	return added
}
