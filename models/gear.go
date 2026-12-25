package models

import "embed"

// Gear holds the loot pieces a keeper can wear and hold (#604): a .vox file
// for each. gear/tiers/<tier> has a tier's helm, chest, cape, sword and
// shield, and gear/uniques the pieces a boss drops. cmd/internal/figure puts
// them on a character. See docs/models.md, "The loot pieces".
//
//go:embed gear
var Gear embed.FS
