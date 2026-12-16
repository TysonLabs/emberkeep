// Package data holds the game's data files, built into the program.
package data

import "embed"

// Codex holds the Codex's entries, one JSON file per category, in codex/.
// See docs/codex.md.
//
//go:embed codex/*.json
var Codex embed.FS
