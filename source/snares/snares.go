package snares

import (
	"context"
	"io"
	"strings"

	"github.com/ronz204/beacon/source/snares/internal/action"
	"github.com/ronz204/beacon/source/spider"
	"github.com/ronz204/beacon/source/system"
	"github.com/ronz204/beacon/source/weaver"
)

type Snares struct {
	ports ports
}

type ports struct {
	weaver.Weaver
	project spider.Project
}

func (p ports) Doctor(ctx context.Context) []spider.Finding {
	return p.project.Doctor(ctx)
}

func (p ports) HasHead(ctx context.Context) bool {
	_, err := system.Git(
		ctx,
		p.project.Worktree(),
		"rev-parse", "--verify", "--quiet", "HEAD",
	)

	return err == nil
}

func (p ports) Settings() action.RuleSettings {
	packs, _ := p.project.Packs()

	return action.RuleSettings{
		Present:   packs.Present,
		Enabled:   packs.Enabled,
		Skip:      packs.Skip,
		Stacks:    packs.Stacks,
		CommitMin: packs.Commit.Min,
		CommitMax: packs.Commit.Max,
	}
}

func (p ports) Added(ctx context.Context) ([]action.AddedLine, error) {
	diff, err := system.Git(
		ctx,
		p.project.Worktree(),
		"diff", "--cached", "-U0", "--no-color", "--no-ext-diff",
		"--no-renames", "--src-prefix=a/", "--dst-prefix=b/",
		"--diff-filter=AM",
	)
	if err != nil {
		return nil, err
	}

	return action.ParseAdded(diff), nil
}

func (p ports) Branch(ctx context.Context) string {
	name, err := system.Git(
		ctx,
		p.project.Worktree(),
		"symbolic-ref", "--short", "-q", "HEAD",
	)
	if err != nil {
		return ""
	}

	name = strings.TrimSpace(name)
	if name == p.defaultBranch(ctx) {
		return ""
	}

	return name
}

func (p ports) defaultBranch(ctx context.Context) string {
	remote, err := system.Git(
		ctx,
		p.project.Worktree(),
		"symbolic-ref", "--short", "-q", "refs/remotes/origin/HEAD",
	)
	if err != nil {
		return ""
	}

	_, name, _ := strings.Cut(strings.TrimSpace(remote), "/")

	return name
}

func New(project spider.Project) Snares {
	return Snares{ports: ports{Weaver: weaver.New(project), project: project}}
}

func (s Snares) Streaming(out io.Writer) Snares {
	s.ports.Weaver = s.ports.Streaming(out)

	return s
}

func (s Snares) PreCommit(ctx context.Context) (PreCommitView, error) {
	result, err := action.PreCommit{Ports: s.ports, Rules: s.ports}.Run(ctx)

	return PreCommitView{
		Blocks:   blockViews(result.Blocks),
		Warnings: nonNil(result.Warnings),
		Checked:  nonNil(result.Checked),
	}, err
}

func (s Snares) CommitMessage(
	ctx context.Context,
	message string,
) CommitMessageView {
	blocks := action.InvalidState(s.ports.Doctor(ctx))
	if len(blocks) == 0 {
		blocks = action.CommitMessage(s.ports.Settings(), message)
	}

	return CommitMessageView{Blocks: blockViews(blocks)}
}

func (s Snares) CI(
	ctx context.Context,
	input CIInput,
) (CIView, error) {
	result, err := action.CI{Ports: s.ports}.Run(ctx, action.CIInput(input))

	risk := result.Diff.Risk
	risk.Reasons = nonNil(risk.Reasons)

	return CIView{
		Revision: result.Revision,
		Scope:    result.Scope,
		Risk:     risk,
		Blocks:   blockViews(result.Blocks),
		Warnings: nonNil(result.Warnings),
		Checked:  nonNil(result.Check.Capabilities),
		Skipped:  nonNil(result.Check.Skipped),
		Comment:  result.Comment,
	}, err
}

func blockViews(blocks []action.Block) []BlockView {
	views := make([]BlockView, 0, len(blocks))

	for _, block := range blocks {
		views = append(views, BlockView(block))
	}

	return views
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}
