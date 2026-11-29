package handle

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ronz204/beacon/source/anchor"
	"github.com/ronz204/beacon/source/router/internal/output"
	"github.com/ronz204/beacon/source/spider"
	"github.com/ronz204/beacon/source/system"
	"github.com/ronz204/beacon/source/weaver"
	"github.com/spf13/cobra"
)

const (
	approvalCode    = "approval_required"
	approvalMessage = "init needs the person's yes"
	approvalHint    = "show the plan to the person; if they say yes, run " +
		"beacon init --approve"
	repositoryCode    = "repository_missing"
	repositoryMessage = "this folder is not inside a git repository"
	repositoryHint    = "run git init, then run beacon init"
	nothingLine       = "init: nothing to change"
	statusHint        = "run beacon status"
	previewLine       = "preview: nothing was written"
	promptText        = "Continue? [y/N] "
	noStackHint       = "no known stack was found: the runners stay empty; " +
		"write them in .beacon/config.yaml when the project has a test " +
		"command"
	goalHint = "tell your agent what this project is for, or run beacon brief"
)

type initResult struct {
	spider.InitView
	Install  *installResult `json:"install,omitempty"`
	Recorded bool           `json:"recorded"`
}

func Init(printer *output.Printer) *cobra.Command {
	var preview, approve bool
	var skip []string

	command := &cobra.Command{
		Use:   "init",
		Short: "Set up Beacon in this repository: plan, one yes, write",
		Args:  cobra.NoArgs,
		RunE: execute(printer, func(
			command *cobra.Command,
			_ []string,
		) (output.Result, *output.Failure) {
			directory, err := os.Getwd()
			if err != nil {
				return output.Result{}, projectFailure(err)
			}

			ctx := command.Context()
			plan, failure := planInit(ctx, directory, skip)
			if failure != nil {
				return output.Result{}, failure
			}

			lines := planLines(plan)

			switch {
			case !plan.needed():
				return output.Result{
					Data:  plan.result(),
					Hint:  statusHint,
					Lines: []string{nothingLine},
				}, nil
			case preview:
				return output.Result{
					Data:  plan.result(),
					Hint:  planHint(plan),
					Lines: append([]string{previewLine}, lines...),
				}, nil
			}

			yes := approve
			if !yes && canAsk(printer) {
				yes = confirmed(command, printer, lines)
			}
			if !yes {
				return output.Result{}, &output.Failure{
					Code:    approvalCode,
					Message: approvalMessage,
					Hint:    approvalHint,
					Details: plan.result(),
					Exit:    output.ExitBlocked,
					Lines:   lines,
				}
			}

			return applyInit(ctx, directory, skip)
		}),
	}

	flags := command.Flags()
	flags.BoolVar(&preview, "preview", false, "show the plan only")
	flags.BoolVar(&approve, "approve", false, "pass the person's yes")
	flags.StringSliceVar(
		&skip,
		"skip",
		nil,
		"leave out hooks, reinject, precommit, permissions or a piece by name",
	)

	return command
}

type initPlan struct {
	view    spider.InitView
	install installRun
}

func (p initPlan) needed() bool {
	return !p.view.Existing || p.hasWork()
}

func (p initPlan) hasWork() bool {
	return len(p.view.Add) > 0 || len(p.install.view.Changes) > 0
}

func (p initPlan) result() initResult {
	install := p.install.result()

	return initResult{InitView: p.view, Install: &install}
}

func planInit(
	ctx context.Context,
	directory string,
	skip []string,
) (initPlan, *output.Failure) {
	_, err := system.Git(ctx, directory, "rev-parse", "--git-dir")
	if err != nil {
		return initPlan{}, &output.Failure{
			Code:    repositoryCode,
			Message: repositoryMessage,
			Hint:    repositoryHint,
		}
	}

	view, err := spider.Init(ctx, directory, true, nil)
	if err != nil {
		return initPlan{}, errorFailure(err)
	}

	options := installOptions(true, skip)

	install, failure := runInstall(ctx, options, false, false)
	if failure != nil {
		return initPlan{}, failure
	}

	return initPlan{view: view, install: install}, nil
}

func applyInit(
	ctx context.Context,
	directory string,
	skip []string,
) (output.Result, *output.Failure) {
	view, err := spider.Init(
		ctx,
		directory,
		false,
		func(project spider.Project) (string, error) {
			return weaver.New(project).Author(ctx)
		},
	)
	if err != nil {
		return output.Result{}, errorFailure(err)
	}

	recorded, failure := recordRunners(ctx, view)
	if failure != nil {
		return output.Result{}, failure
	}

	run, failure := runInstall(ctx, installOptions(false, skip), false, true)
	if failure != nil {
		return output.Result{}, failure
	}

	done := initPlan{view: view, install: run}
	data := done.result()
	data.Recorded = recorded

	return output.Result{
		Data:  data,
		Hint:  planHint(done),
		Lines: doneLines(view, run, recorded),
	}, nil
}

func recordRunners(
	ctx context.Context,
	view spider.InitView,
) (bool, *output.Failure) {
	project, failure := locateProject()
	if failure != nil {
		return false, failure
	}

	_, payload, err := project.RunnersToAdd(view.Scan.Runners)
	if err != nil {
		return false, errorFailure(err)
	}
	if payload == nil {
		return false, nil
	}

	recorded, err := weaver.New(project).Record(ctx, payload, true)
	if err != nil {
		failure := errorFailure(err)
		failure.Lines = changeLines(recorded.Changes)

		return false, failure
	}

	return true, nil
}

func planHint(plan initPlan) string {
	switch {
	case plan.view.Existing:
		return ""
	case len(plan.view.Scan.Runners) == 0:
		return noStackHint
	}

	return goalHint
}

func planLines(plan initPlan) []string {
	view := plan.view
	lines := []string{"stack: " + stacksText(view.Scan.Stacks)}

	for _, runner := range view.Add {
		lines = append(lines, fmt.Sprintf(
			"runner %s: %s (runs in the CI, needs a yes)",
			runner.Name,
			strings.Join(runner.Run, " "),
		))
	}
	if !view.Existing {
		lines = append(lines, createLine(view.Records))
	}

	return append(lines, changeSummary(plan.install.view.Changes, planVerbs)...)
}

func createLine(records []spider.InitRecord) string {
	capabilities, questions := 0, 0
	for _, record := range records {
		switch record.Type {
		case "capability":
			capabilities++
		case "question":
			questions++
		}
	}

	return fmt.Sprintf(
		"create .beacon with %s (proposed) and %s",
		plural(capabilities, "capability", "capabilities"),
		plural(questions, "open question", "open questions"),
	)
}

func plural(count int, one, many string) string {
	if count == 1 {
		return "1 " + one
	}

	return fmt.Sprintf("%d %s", count, many)
}

var planVerbs = map[string]string{
	"create": "install",
	"update": "update",
	"delete": "remove",
}

var doneVerbs = map[string]string{
	"create": "installed",
	"update": "updated",
	"delete": "removed",
}

var changeActions = []string{"create", "update", "delete"}

func changeSummary(
	changes []anchor.ChangeView,
	verbs map[string]string,
) []string {
	var lines []string

	for _, action := range changeActions {
		var chosen []anchor.ChangeView
		for _, change := range changes {
			if change.Action == action {
				chosen = append(chosen, change)
			}
		}

		files, rules, skills := groupChanges(chosen)
		if len(files) > 0 {
			lines = append(lines, verbs[action]+" "+strings.Join(files, ", "))
		}
		if pieces := pieceCounts(rules, skills); pieces != "" {
			lines = append(lines, verbs[action]+" "+pieces+" in .claude")
		}
	}

	return lines
}

func pieceCounts(rules, skills int) string {
	var parts []string

	if rules > 0 {
		parts = append(parts, plural(rules, "rule", "rules"))
	}
	if skills > 0 {
		parts = append(parts, plural(skills, "skill", "skills"))
	}

	return strings.Join(parts, " and ")
}

func groupChanges(changes []anchor.ChangeView) ([]string, int, int) {
	var files []string
	rules, skills := 0, 0

	for _, change := range changes {
		switch {
		case hasPart(change, "rule"):
			rules++
		case hasPart(change, "skill"):
			skills++
		default:
			files = append(files, change.Path)
		}
	}

	return files, rules, skills
}

func hasPart(change anchor.ChangeView, part string) bool {
	for _, candidate := range change.Parts {
		if candidate == part {
			return true
		}
	}

	return false
}

func doneLines(
	view spider.InitView,
	run installRun,
	recorded bool,
) []string {
	lines := []string{
		doneHeadline(view),
		"stack: " + stacksText(view.Scan.Stacks),
	}

	if !view.Existing {
		lines = append(lines, "created .beacon with "+plural(
			len(view.Records),
			"record",
			"records",
		))
	}
	if recorded {
		for _, runner := range view.Add {
			lines = append(lines, fmt.Sprintf(
				"recorded runner %s: %s",
				runner.Name,
				strings.Join(runner.Run, " "),
			))
		}
	}

	lines = append(lines, changeSummary(run.view.Changes, doneVerbs)...)

	return lines
}

func doneHeadline(view spider.InitView) string {
	if view.Existing {
		return "init: finished the setup"
	}

	return "init: set up this repository"
}

func stacksText(stacks []string) string {
	if len(stacks) == 0 {
		return "none found"
	}

	return strings.Join(stacks, ", ")
}

func canAsk(printer *output.Printer) bool {
	return !printer.JSON && personAtTerminal()
}

func personAtTerminal() bool {
	if strings.HasPrefix(os.Getenv("BEACON_ACTOR"), "agent:") {
		return false
	}

	return isTerminal(os.Stdin) && isTerminal(os.Stdout)
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()

	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func confirmed(
	command *cobra.Command,
	printer *output.Printer,
	lines []string,
) bool {
	for _, line := range lines {
		fmt.Fprintln(printer.Stdout, line)
	}
	fmt.Fprint(printer.Stdout, promptText)

	answer, _ := bufio.NewReader(command.InOrStdin()).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))

	return answer == "y" || answer == "yes"
}
