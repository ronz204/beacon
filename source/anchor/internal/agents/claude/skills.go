package claude

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/ronz204/beacon/source/anchor/internal/agents"
)

func InstalledSkills(root string) []string {
	folder := filepath.Join(root, filepath.FromSlash(skillFolder))

	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil
	}

	var names []string
	for _, entry := range entries {
		name, found := strings.CutPrefix(entry.Name(), agents.PiecePrefix)
		if !found || !entry.IsDir() {
			continue
		}

		file := filepath.Join(folder, entry.Name(), "SKILL.md")
		if _, err := os.Stat(file); err == nil {
			names = append(names, name)
		}
	}

	return names
}
