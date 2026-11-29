package assets

import "embed"

//go:embed method.md
var Method string

//go:embed attributes.txt
var Attributes string

//go:embed claude/settings.json
var ClaudeSettings string

//go:embed common
var Common embed.FS
