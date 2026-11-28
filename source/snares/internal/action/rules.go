package action

import (
	"context"
	"slices"

	"github.com/ronz204/beacon/source/spider"
)

const (
	BlockCommitMessage = "commit_message"
	BlockBranchName    = "branch_name"
	BlockLongLines     = "long_lines"
	BlockDomainImports = "domain_purity"
)

const (
	commitHint = "rewrite the subject as type(scope): subject; the commit " +
		"rule of the git pack says how"
	branchHint = "rename the branch with git branch -m <type>/<slug>"
	linesHint  = "split the lines the way the format rule says"
	domainHint = "the domain imports only the kernel and the pure standard " +
		"library; move the work to action or driver"
)

func (s RuleSettings) wants(pack, piece string) bool {
	if !s.Present || !slices.Contains(s.Enabled, pack) {
		return false
	}

	return !slices.Contains(s.Skip, piece)
}

func (s RuleSettings) limits() (int, int) {
	minimum, maximum := s.CommitMin, s.CommitMax
	if minimum <= 0 {
		minimum = defaultCommitMin
	}
	if maximum <= 0 {
		maximum = max(defaultCommitMax, minimum+commitWindow)
	}

	return min(minimum, maximum), maximum
}

func InvalidState(findings []spider.Finding) []Block {
	block := invalidState(findings)
	if block == nil {
		return nil
	}

	return []Block{*block}
}

func CommitMessage(settings RuleSettings, message string) []Block {
	if !settings.wants("git", "commit") {
		return nil
	}

	minimum, maximum := settings.limits()

	return blockOf(
		BlockCommitMessage,
		"the commit message breaks the commit rule",
		commitHint,
		commitProblems(message, minimum, maximum),
	)
}

func blockOf(kind, message, hint string, items []string) []Block {
	if len(items) == 0 {
		return nil
	}

	return []Block{{Kind: kind, Message: message, Hint: hint, Items: items}}
}

func (p PreCommit) rules(ctx context.Context) ([]Block, error) {
	if p.Rules == nil {
		return nil, nil
	}

	settings := p.Rules.Settings()

	var blocks []Block

	if settings.wants("git", "branch") {
		blocks = append(blocks, blockOf(
			BlockBranchName,
			"the branch name breaks the branch rule",
			branchHint,
			branchProblems(p.Rules.Branch(ctx)),
		)...)
	}

	checkLines := settings.wants("core", "format")
	checkDomain := settings.wants("arch", "domain") &&
		slices.Contains(settings.Stacks, "go")
	if !checkLines && !checkDomain {
		return blocks, nil
	}

	added, err := p.Rules.Added(ctx)
	if err != nil {
		return blocks, err
	}

	if checkLines {
		blocks = append(blocks, blockOf(
			BlockLongLines,
			"added lines are longer than the format rule allows",
			linesHint,
			longLines(added, settings.Stacks),
		)...)
	}
	if checkDomain {
		blocks = append(blocks, blockOf(
			BlockDomainImports,
			"added domain code breaks the domain rule",
			domainHint,
			domainProblems(added),
		)...)
	}

	return blocks, nil
}
