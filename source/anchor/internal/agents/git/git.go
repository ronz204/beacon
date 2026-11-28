package git

import (
	"github.com/ronz204/beacon/source/anchor/internal/agents"
	"github.com/ronz204/beacon/source/anchor/internal/domain/blocks"
)

const (
	shebang      = "#!/bin/sh"
	messageBlock = "# BEGIN BEACON (managed block: do not edit inside)\n" +
		"if command -v beacon >/dev/null 2>&1; then\n" +
		"  beacon snares commit-msg \"$1\" || exit $?\n" +
		"fi\n" +
		"# END BEACON"
	block = "# BEGIN BEACON (managed block: do not edit inside)\n" +
		"if command -v beacon >/dev/null 2>&1; then\n" +
		"  beacon snares pre-commit || exit $?\n" +
		"fi\n" +
		"# END BEACON"
)

func Contribute(path string) (agents.Contribution, error) {
	return hook(path, agents.PartPrecommit, block)
}

func ContributeCommitMessage(path string) (agents.Contribution, error) {
	return hook(path, agents.PartCommitMsg, messageBlock)
}

func hook(
	path string,
	part agents.Part,
	text string,
) (agents.Contribution, error) {
	parsed, err := blocks.ParseBlock(text)
	if err != nil {
		return agents.Contribution{}, err
	}

	return agents.Contribution{
		Blocks: []agents.BlockFile{{
			Path:     path,
			Part:     part,
			Block:    parsed,
			Preamble: shebang,
		}},
	}, nil
}
