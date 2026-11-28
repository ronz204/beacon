package claude

import (
	"os"
	"path/filepath"
	"strings"
)

func InstalledSkills(root string) []string {
	folder := filepath.Join(root, filepath.FromSlash(skillFolder))

	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil
	}

	var names []string
	for _, entry := range entries {
		name, found := strings.CutPrefix(entry.Name(), piecePrefix)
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
