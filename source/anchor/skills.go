package anchor

import "github.com/ronz204/beacon/source/anchor/internal/agents/claude"

func InstalledSkills(root string) []string {
	return claude.InstalledSkills(root)
}
